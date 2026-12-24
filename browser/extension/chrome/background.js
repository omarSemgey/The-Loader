
const pendingDownloads = new Set();

const REQUEST_MAX_AGE = 30_000;
const MAX_RECENT_REQUESTS = 500;
const NATIVE_MESSAGE_TIMEOUT = 120_000;
const MIN_DOWNLOAD_SIZE = 2 * 1024 * 1024;

const capturedHeaderNames = new Set([
    "authorization",
    "accept",
    "accept-language",
    "origin"
]);

let requestStorageQueue = Promise.resolve();
let recoveryStorageQueue = Promise.resolve();

function serialize(queue, operation) {
    const result = queue.then(operation);
    return result;
}

function queueRequestStorage(operation) {
    const result = requestStorageQueue.then(operation);
    requestStorageQueue = result.catch(error => {
        console.error("Failed to update recent requests:", error);
    });
    return result;
}

function queueRecoveryStorage(operation) {
    const result = recoveryStorageQueue.then(operation);
    recoveryStorageQueue = result.catch(error => {
        console.error("Failed to update recovery ledger:", error);
    });
    return result;
}

function pruneRecentRequests(requests) {
    const now = Date.now();

    const validRequests = requests.filter(
        request => now - request.timestamp <= REQUEST_MAX_AGE
    );

    while (validRequests.length > MAX_RECENT_REQUESTS) {
        validRequests.shift();
    }

    return validRequests;
}

function storeRecentRequest(url, request) {
    return queueRequestStorage(async () => {
        const result = await browser.storage.session.get("recentRequests");
        const requests = result.recentRequests || [];

        requests.push({ url, ...request });

        await browser.storage.session.set({
            recentRequests: pruneRecentRequests(requests)
        });
    });
}

function consumeRecentRequest(url, cookieStoreId) {
    return queueRequestStorage(async () => {
        const result = await browser.storage.session.get("recentRequests");
        const requests = pruneRecentRequests(result.recentRequests || []);

        let index = requests.findIndex(
            request =>
                request.url === url &&
                request.cookieStoreId === cookieStoreId
        );

        if (index === -1) {
            index = requests.findIndex(request => request.url === url);
        }

        if (index === -1) {
            await browser.storage.session.set({
                recentRequests: requests
            });
            return null;
        }

        const [request] = requests.splice(index, 1);

        await browser.storage.session.set({
            recentRequests: requests
        });

        return request;
    });
}

browser.webRequest.onSendHeaders.addListener(
    details => {
        const headers = {};

        for (const header of details.requestHeaders || []) {
            const name = header.name.toLowerCase();

            if (
                capturedHeaderNames.has(name) &&
                header.value !== undefined
            ) {
                headers[name] = header.value;
            }
        }

        storeRecentRequest(details.url, {
            headers,
            timestamp: Date.now(),
            cookieStoreId: details.cookieStoreId
        }).catch(error => {
            console.error("Failed to capture request:", error);
        });
    },
    {
        urls: ["http://*/*", "https://*/*"]
    },
    ["requestHeaders", "extraHeaders"]
);

function addRecoveryEntry(downloadId) {
    return queueRecoveryStorage(async () => {
        const result = await browser.storage.local.get("pausedDownloads");
        const downloads = result.pausedDownloads || [];

        if (!downloads.includes(downloadId)) {
            downloads.push(downloadId);
        }

        await browser.storage.local.set({
            pausedDownloads: downloads
        });
    });
}

function removeRecoveryEntry(downloadId) {
    return queueRecoveryStorage(async () => {
        const result = await browser.storage.local.get("pausedDownloads");
        const downloads = (result.pausedDownloads || []).filter(
            id => id !== downloadId
        );

        await browser.storage.local.set({
            pausedDownloads: downloads
        });
    });
}

async function recoverInterruptedDownloads() {
    try {
        const result = await browser.storage.local.get("pausedDownloads");
        const downloads = result.pausedDownloads || [];

        for (const id of downloads) {
            try {
                const [item] = await browser.downloads.search({ id });

                if (item && item.state === "in_progress" && item.paused) {
                    await browser.downloads.resume(id);
                    console.log(`Recovered browser download ${id}`);
                }

                await removeRecoveryEntry(id);

            } catch (error) {
                console.error(`Failed to recover download ${id}:`, error);
            }
        }

    } catch (error) {
        console.error("Failed to recover interrupted downloads:", error);
    }
}

const recoveryPromise = recoverInterruptedDownloads();

function sendNativeMessageWithTimeout(message) {
    return new Promise((resolve, reject) => {
        const timeoutId = setTimeout(() => {
            reject(new Error("Native messaging timed out"));
        }, NATIVE_MESSAGE_TIMEOUT);

        browser.runtime.sendNativeMessage(
            "the_loader",
            message
        ).then(
            response => {
                clearTimeout(timeoutId);
                resolve(response);
            },
            error => {
                clearTimeout(timeoutId);
                reject(error);
            }
        );
    });
}

browser.downloads.onCreated.addListener(async item => {
    await recoveryPromise;

    if (item.byExtensionId === browser.runtime.id) return;
    if (pendingDownloads.has(item.id)) return;
    if (item.fileSize >= 0 && item.fileSize < MIN_DOWNLOAD_SIZE) return;

    pendingDownloads.add(item.id);

    let tracked = false;
    let paused = false;
    let handedOff = false;

    try {
        const url = new URL(item.url);

        if (url.protocol !== "http:" && url.protocol !== "https:") {
            return;
        }

        const capturedRequest = await consumeRecentRequest(
            url.href,
            item.cookieStoreId
        );

        const requestHeaders = capturedRequest
            ? capturedRequest.headers
            : {};

        await addRecoveryEntry(item.id);
        tracked = true;

        await browser.downloads.pause(item.id);
        paused = true;

        const [currentDownload] = await browser.downloads.search({
            id: item.id
        });

        if (!currentDownload || !currentDownload.paused) {
            paused = false;
            return;
        }

        const cookieQuery = {
            url: url.href
        };

        if (item.cookieStoreId) {
            cookieQuery.storeId = item.cookieStoreId;
        }

        const cookies = await browser.cookies.getAll(cookieQuery);

        const cookieHeader = cookies
            .map(cookie => `${cookie.name}=${cookie.value}`)
            .join("; ");

        const downloadInfo = {
            type: "download",
            url: url.href,
            cookie: cookieHeader,
            referrer: item.referrer || "",
            userAgent: navigator.userAgent,
            headers: requestHeaders
        };

        const response = await sendNativeMessageWithTimeout(downloadInfo);

        if (!response || !response.accepted) {
            console.error("The-Loader rejected the download:", response);
            return;
        }

        handedOff = true;

        await browser.downloads.cancel(item.id);

        await browser.downloads.erase({
            id: item.id
        });

        await removeRecoveryEntry(item.id);
        tracked = false;

    } catch (error) {
        console.error("The-Loader:", error);

        if (handedOff) {
            console.error(
                "The-Loader accepted the download, but the browser failed to cancel its original download."
            );
        }

    } finally {
        if (paused && !handedOff) {
            try {
                await browser.downloads.resume(item.id);
                console.log(`Resumed browser download ${item.id}`);

                if (tracked) {
                    await removeRecoveryEntry(item.id);
                    tracked = false;
                }

            } catch (resumeError) {
                console.error(
                    "Failed to resume browser download:",
                    resumeError
                );
            }
        } else if (tracked && !paused) {
            await removeRecoveryEntry(item.id);
        }

        pendingDownloads.delete(item.id);
    }
});
