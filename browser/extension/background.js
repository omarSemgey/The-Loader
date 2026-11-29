const pendingDownloads = new Set();

const recentRequests = new Map();

const capturedHeaderNames = new Set([
    "authorization",
    "accept",
    "accept-language",
    "origin"
]);

browser.webRequest.onSendHeaders.addListener(
    (details) => {
        const headers = {};

        for (const header of details.requestHeaders || []) {
            const name = header.name.toLowerCase();

            if ( capturedHeaderNames.has(name) && header.value !== undefined ) {
                headers[name] = header.value;
            }
        }

        if (Object.keys(headers).length === 0) return;

        recentRequests.set(details.url, {
            headers,
            timestamp: details.timeStamp,
            cookieStoreId: details.cookieStoreId
        });
    },
    {
        urls: ["http://*/*", "https://*/*"]
    },
    ["requestHeaders"]
);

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

        await browser.downloads.pause(item.id);
        paused = true;

       const [currentDownload] = await browser.downloads.search({ id: item.id });

        if (!currentDownload || !currentDownload.paused) {
            return;
        }

        const capturedRequest = recentRequests.get(url.href);

        const requestHeaders = (capturedRequest && ((Date.now() - capturedRequest.timestamp) < 30000)) ? capturedRequest.headers : {};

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

       const response = await browser.runtime.sendNativeMessage(
            "the_loader",
            downloadInfo
        );

       if (!response || !response.accepted) {
            console.error("The-Loader rejected the download:", response);
            return;
        }

        handedOff = true;

        await browser.downloads.cancel(item.id);
        await browser.downloads.erase({ id: item.id });

    } catch (error) {
        console.error("The-Loader:", error);

        if (handedOff) {
            console.error("The-Loader accepted the download, but Firefox failed to cancel its original download.");
        }
    } finally {
        if (paused && !handedOff) {
            try {
                await browser.downloads.resume(item.id);
                console.log(`Resumed Firefox download ${item.id}`);
            } catch (resumeError) {
                console.error("Failed to resume Firefox download:", resumeError);
            }
        }

        pendingDownloads.delete(item.id);
    }
});