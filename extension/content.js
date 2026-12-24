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
        console.log(response);
    } catch (error) {
        console.error(error);
    }

    
});
