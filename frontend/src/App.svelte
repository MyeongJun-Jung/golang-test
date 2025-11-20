<script>
    import currentPath, { navigate } from "./router.js";

    import Nav from "./components/Nav.svelte";
    import Home from "./routes/Home.svelte";
    import About from "./routes/About.svelte";

    let path;

    console.log("init")

    $: path = $currentPath;
</script>

<Nav />

{#if path === "/"}
    <Home />
{:else if path === "/about"}
    <About />
{:else}
    <h1>404 Not Found</h1>
{/if}
