<script>
	import '#mono-svelte/styles.css'

	let { children } = $props()
</script>

{@render children()}
