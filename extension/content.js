document.addEventListener("keydown", async (event) => {
    if (!event.altKey || event.key !== "j") {
        return;
    }

    const text = window.getSelection().toString().trim();

    if (!text) {
        return;
    }

    try {
        const response = await browser.runtime.sendMessage({
                action: "getUnknownWords",
                str: text 
        });
        
        unknownWords = JSON.parse(response);
        nodes = getTextNodes();
        for (node of nodes) {
            highlightUnknownWords(node, unknownWords);
        }
    } catch (error) {
        console.error(error);
    }
    
});

function getTextNodes() {
    const treeWalker = document.createTreeWalker(
        document.body,
        NodeFilter.SHOW_TEXT
    );

    const nodes = [];
    while (treeWalker.nextNode()) {
        nodes.push(treeWalker.currentNode); 
    }

    return nodes;
}

function highlightUnknownWords(node, unknownWords) {
    if (unknownWords.length == 0) {
        return;
    }

    // Sorting ensures that longer words take presedence over
    // short ones during the matching process
    const pattern = unknownWords
        .filter(w => w.length > 0)
        .sort((a, b) => b.length - a.length)
        .join("|");

    if (!pattern) {
        return;
    }

    // g flag indicates global; required for matchAll()
    // u flag indicates unicode since we are working with japanese chars
    const regex = new RegExp(pattern, "gu");
    const text = node.textContent;
    const fragment = document.createDocumentFragment();

    let last = 0;
    for (const match of text.matchAll(regex)) {
        // this appends the text preceding the match
        fragment.appendChild(
            document.createTextNode(
                text.slice(last, match.index)
            )
        );

        // create a span that highlights the unknown word
        // according to highlight.css
        const span = document.createElement("span");
        span.className = "unknown-word";
        span.textContent = match[0];

        fragment.appendChild(span);

        last = match.index + match[0].length;
    }
    
    // no match (shouldn't happen)
    if (last == 0) {
        return;
    }

    // append the remaining text
    fragment.appendChild(
        document.createTextNode(text.slice(last))
    );

    node.replaceWith(fragment);
}

// TODO: make popup pretty
function createPopup() {
    const popup = document.createElement("div");

    popup.id = "goshu-actions";
    popup.hidden = true;

    popup.innerHTML = `<h3 id="word-actions"></h3>
        <button id="add-word-as-known" class="popup-button">Add word</button>
        <button id="ignore-word" class="popup-button">Ignore word</botton>`;

    document.body.appendChild(popup);
    return popup;
}

const popup = createPopup();
const ignoreWordBtn = popup.querySelector("#ignore-word");
const addWordAsKnownBtn = popup.querySelector("#add-word-as-known");

ignoreWordBtn.addEventListener("click", async (event) => {
    word = popup.querySelector("#word-actions").textContent;

    try {
        const response = await browser.runtime.sendMessage({
            action: "ignoreWord",
            word: word
        });

        removeHighlight(word);
    } catch (error) {
        console.log(error);
    }
});

function removeHighlight(word) {
    const spans = document.querySelectorAll(".unknown-word");

    for (const span of spans) {
        if (span.textContent == word) {
            span.replaceWith(document.createTextNode(span.textContent));
        }
    }
}

addWordAsKnownBtn.addEventListener("click", async (event) => {
    word = popup.querySelector("#word-actions").textContent;

    try {
        const response = await browser.runtime.sendMessage({
            action: "addWordAsKnown",
            word: word
        });

        removeHighlight(word);
    } catch (error) {
        console.log(error);
    }
});

document.addEventListener("click", event => {
    const span = event.target.closest(".unknown-word");

    if (span) {
        const rect = span.getBoundingClientRect();

        popup.querySelector("#word-actions").textContent = span.textContent;
        popup.style.left = `${rect.left}px`;
        popup.style.top = `${rect.bottom + 5}px`;
        popup.hidden = false;
    } else if (!popup.contains(event.target)) {
        popup.hidden = true;
    }
});
