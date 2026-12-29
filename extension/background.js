const BACKEND_URL = "http://127.0.0.1:8080";

browser.runtime.onMessage.addListener((msg, sender) => {
    if (msg.action === "getUnknownWords") {
    	return getUnknownWords(msg.str);
    } else if (msg.action == "ignoreWord") {
		return ignoreWord(msg.word);
	} else if (msg.action == "addWordAsKnown") {
		return addWordAsKnown(msg.word);
	}
});

async function getUnknownWords(str) {
	const params = new URLSearchParams({ str });

	const response = await fetch(
        `${BACKEND_URL}/query?${params}`
    );

	if (!response.ok) {
		throw new Error(`HTTP error: ${response.status}`);
	}

	return response.text();
}

async function ignoreWord(word) {
	const param = new URLSearchParams({ word });

	const response = await fetch(
        `${BACKEND_URL}/ignore?${param}`
	);

	if (!response.ok) {
		throw new Error(`HTTP error: ${response.status}`);
	}
}

async function addWordAsKnown(word) {
	const param = new URLSearchParams({ word });

	const response = await fetch(
        `${BACKEND_URL}/add-known?${param}`
	);

	if (!response.ok) {
		throw new Error(`HTTP error: ${response.status}`);
	}
}
