import { writable } from "svelte/store";

const currentPath = writable(window.location.pathname);

export function navigate(path: string) {
    window.history.pushState({}, "", path);
    currentPath.set(path);
}

window.addEventListener("popstate", () => {
    currentPath.set(window.location.pathname);
});

export default currentPath;
