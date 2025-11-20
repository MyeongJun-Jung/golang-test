<script>
    import { navigate } from "../router.js";
</script>

<nav>
    <a href="/" on:click|preventDefault={() => navigate("/")}>Home</a>
    <a href="/about" on:click|preventDefault={() => navigate("/about")}>About</a>
</nav>
