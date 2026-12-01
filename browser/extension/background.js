
const pendingDownloads = new Set();
const recentRequests = new Map();

const REQUEST_MAX_AGE = 30_000;
const MAX_RECENT_REQUESTS = 500;
const REQUEST_PRUNE_INTERVAL = 10_000;
const NATIVE_MESSAGE_TIMEOUT = 120_000;

const capturedHeaderNames = new Set([
    "authorization",
    "accept",
    "accept-language",
    "origin"
]);

// Count individual requests, not URL entries.
function getRecentRequestCount() {
    let count = 0;

    for (const requests of recentRequests.values()) {
        count += requests.length;
    }

    return count;
}

// Remove expired requests and enforce the global size limit.
function pruneRecentRequests() {
    const now = Date.now();

    for (const [url, requests] of recentRequests) {
        const validRequests = requests.filter(
            request => now - request.timestamp <= REQUEST_MAX_AGE
        );

        if (validRequests.length === 0) {
            recentRequests.delete(url);
        } else if (validRequests.length !== requests.length) {
            recentRequests.set(url, validRequests);
        }
    }

    while (getRecentRequestCount() > MAX_RECENT_REQUESTS) {
        let oldestUrl = null;
        let oldestTimestamp = Infinity;

        for (const [url, requests] of recentRequests) {
            if (requests[0].timestamp < oldestTimestamp) {
                oldestTimestamp = requests[0].timestamp;
                oldestUrl = url;
            }
        }

        if (oldestUrl === null) break;

        const requests = recentRequests.get(oldestUrl);
        requests.shift();

        if (requests.length === 0) {
            recentRequests.delete(oldestUrl);
        }
    }
}

// Add a request to its URL queue.
function storeRecentRequest(url, request) {
    const requests = recentRequests.get(url) || [];

    requests.push(request);
    recentRequests.set(url, requests);

    pruneRecentRequests();
}

// Consume the oldest eligible request for a URL.
function consumeRecentRequest(url, cookieStoreId) {
    pruneRecentRequests();

    const requests = recentRequests.get(url);

    if (!requests || requests.length === 0) {
        return null;
    }

    // Prefer a request from the same Firefox container.
    let index = requests.findIndex(
        request => request.cookieStoreId === cookieStoreId
    );

    // Fall back to FIFO when no exact container match exists.
    if (index === -1) {
        index = 0;
    }

    const [request] = requests.splice(index, 1);

    if (requests.length === 0) {
        recentRequests.delete(url);
    }

    return request;
}

// Periodically remove expired requests.
setInterval(pruneRecentRequests, REQUEST_PRUNE_INTERVAL);

// Capture outgoing request headers.
browser.webRequest.onSendHeaders.addListener(
    (details) => {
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

        // Store even requests without captured headers.
        // Otherwise, they could cause subsequent requests
        // to receive the wrong authorization headers.
        storeRecentRequest(details.url, {
            headers,
            timestamp: Date.now(),
            cookieStoreId: details.cookieStoreId
        });
    },
    {
        urls: ["http://*/*", "https://*/*"]
    },
    ["requestHeaders"]
);

// Send a message to the native host with a timeout.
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

// Intercept Firefox downloads.
browser.downloads.onCreated.addListener(async (item) => {
    if (item.byExtensionId === browser.runtime.id) return;
    if (pendingDownloads.has(item.id)) return;

    pendingDownloads.add(item.id);

    let paused = false;
    let handedOff = false;

    try {
        const url = new URL(item.url);

        if (url.protocol !== "http:" && url.protocol !== "https:") {
            return;
        }

        // Consume synchronously, before any await.
        const capturedRequest = consumeRecentRequest(
            url.href,
            item.cookieStoreId
        );

        const requestHeaders = capturedRequest
            ? capturedRequest.headers
            : {};

        await browser.downloads.pause(item.id);
        paused = true;

        const [currentDownload] = await browser.downloads.search({
            id: item.id
        });

        if (!currentDownload || !currentDownload.paused) {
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

    } catch (error) {
        console.error("The-Loader:", error);

        if (handedOff) {
            console.error(
                "The-Loader accepted the download, but Firefox failed to cancel its original download."
            );
        }

    } finally {
        if (paused && !handedOff) {
            try {
                await browser.downloads.resume(item.id);

                console.log(`Resumed Firefox download ${item.id}`);
            } catch (resumeError) {
                console.error(
                    "Failed to resume Firefox download:",
                    resumeError
                );
            }
        }

        pendingDownloads.delete(item.id);
    }
});
