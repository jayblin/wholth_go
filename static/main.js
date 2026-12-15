"use strict";

function windowQueryParameterSet(key, value) {
    const query = new URLSearchParams(window.location.search);

    query.set(key, value);

    history.replaceState(null, "", `?${query}`);
}

function windowQueryParameterDelete(key, value) {
    const query = new URLSearchParams(window.location.search);

    query.delete(key);

    history.replaceState(null, "", `?${query}`);
}

function enableFormElements(form) {
    for(const input of form?.elements ?? []) {
        if (!input.dataset.skip_enabler) {
            input.disabled = false;
        }
    }
}

function notificationsUpdateCounter(byHowMuch) {
    const counter = document.getElementById("notifications-counter");

    if (!counter) {
        return;
    }

    if ("flex" !== counter.style.display) {
        counter.style.display = "flex";
    }

    const currentCount = Number(counter.innerText ?? 0);
    const newCount = currentCount + byHowMuch;
    if  (newCount >= 100) {
        counter.innerText = "∞";
    } else {
        counter.innerText = newCount;
    }
}

function htmzHandleResponse(event) {
    const iframe = event.target;

    // TODO if body contains only text then push that text as a notification
    for (const ch of iframe.contentDocument.body.childNodes) {
        const id = ch.getAttribute?.('id');

        if (!id) {
            continue;
        }

        if ("notifications" === id) {
            const notificationCount = ch?.children?.length;
            notificationsUpdateCounter(notificationCount);

            document.getElementById("notifications")?.prepend(...(ch.childNodes));
            document.getElementById("notifications-container")?.style?.removeProperty("display");
        } else {
            let element = document.getElementById(id);
            element.replaceWith(ch);
            element = document.getElementById(id);

            if (element.form) {
                enableFormElements(element.form);
            }
        }
    }
    const progressBars = document.querySelectorAll("progress");
    for (const pb of progressBars) {
        progressBarInit(pb);
    }
    // window.top.history.replaceState(null, "", iframe.contentDocument.location.pathname);
}

/**
 * @see https://leanrada.com/htmz/
 */
function htmzOnLoad(event) {
    htmzHandleResponse(event);
    loaderUninstall(event);
}

let debounceId = null;

function debounce(callback) {
    if (debounceId) {
        clearTimeout(debounceId);
    }

    debounceId = setTimeout(callback, 300);
}

function paginate(event) {
    debounce(() => {
        const form = event.target.form;

        try {
            if (form.elements.affect_query) {
                windowQueryParameterSet(
                    "page_number",
                    form.elements.page_number.value
                );
            }
        } finally {
            form.onsubmit(event);
        }
    });
}

function paginateUp(event) {
    event.preventDefault();
    event.target.form.elements.page_number.stepUp();
    paginate(event);
}

function paginateDown(event) {
    event.preventDefault();
    event.target.form.elements.page_number.stepDown();
    paginate(event);
}

// TODO rename to toggleSiblings
function disableSiblings(event) {
    let parent = event.target.parentElement;
    let i = 0;

    while (undefined !== parent.dataset.toggleable_bubble && i < 10) {
        i++;
        parent = parent.parentElement;
    }

    parent.querySelectorAll("input,button,select").forEach(
        (e) => e !== event.target
            && (e.disabled = ("hidden" === e.type ?
                false :
                !event.target.checked))
    );
}

function onSubmit(event) {
    // event.preventDefault();

    loaderInstall(event);

    const form = event.target.form ?? event.target;

    // form.submit();

    // Костыль для safari. Поля формы дисеблятся до того как форма отправится. гениально.
    setTimeout(() => {
        for(const input of form.elements) {
            if (!input.dataset.skip_disabler && "hidden" !== input.type) {
                input.disabled = true;
            }
        }
    }, 10);
}

function searchOnSubmit(event) {
    onSubmit(event);
}

function searchOnInput(event) {
    debounce(() => 
        event.target.form.submit_btn.disabled = !(event.target.value.length > 0)
    );
}

function searchOnClick(event) {
    const form = event.target.form;

    if (form.elements.affect_query) {
        windowQueryParameterSet("q", form.elements.q.value);
    }

    onSubmit(event);
}

function searchOnClear(event) {
    const form = event.target.form;

    form.q.value = ``;
    form.elements.submit_btn.disabled = true;

    if (form.elements.affect_query) {
        windowQueryParameterDelete("q");
    }
}

function loaderInstall(event) {
    const loader = document.querySelector("#loader");
    if (loader) {
        loader.style.display = "flex";
    }
}

function loaderUninstall(event) {
    const loader = document.querySelector("#loader");
    if (loader) {
        loader.style.display = "none";
    }
}

// Утилита для расчёта веса ингредиентов в порции.
const portionSize = {
    _inited: false,
    _numbers: [],
    _ingredientsMass: 0,

    init(ingredientsMass) {
        if (this.inited) {
            return;
        }

        this._inited = true;
        this._numbers = document.querySelectorAll(
            `#portion_items input[type="number"]`
        );
        this._ingredientsMass = Number(ingredientsMass);
    },

    handleInput(event) {
        const dialog = event.currentTarget;
        switch(event.target.name) {
            case "portion_mass_range": {
                const portionMass = this._ingredientsMass * event.target.value;
                dialog.children.portion_mass_number.value = portionMass.toFixed(0);
                this.updateNumbers(portionMass);
                return;
            }
            case "portion_mass_number": {
                const portionMass = Number(event.target.value); 
                dialog.children.portion_mass_range.value = portionMass / this._ingredientsMass;
                this.updateNumbers(portionMass);
                return;
            }
        }

        if (event.target.dataset.initial) {
            const portionMass = this._ingredientsMass * Number(event.target.value) / Number(event.target.dataset.initial);

            dialog.children.portion_mass_number.value = portionMass.toFixed(0);
            dialog.children.portion_mass_range.value = portionMass / this._ingredientsMass;
            this.updateNumbers(portionMass);
        }
    },

    updateNumbers(portionMass) {
        this._numbers.forEach(n => {
            n.value = (Number(n.dataset.initial)/this._ingredientsMass * portionMass)
                .toFixed(0);
        });
    },
};

function progressBarInit(pb) {
    if (!pb) {
        return;
    }

    // const secnt = document.getElementById("secnt");
    let count = 0;

    const intervalId = setInterval(() => {
        count++;
        pb.value = count;
        // secnt.innerText = 5 - count;
        if (count >= 5) {
            clearInterval(intervalId);
            pb.parentElement.style.display = "none";
        }
    }, 1_000);
}

window.addEventListener("pageshow", () => {
    loaderUninstall();
});

window.addEventListener("beforeunload", () => {
    loaderInstall();
});
