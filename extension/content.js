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
