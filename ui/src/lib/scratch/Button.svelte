<script>
	import './styles.css'

	let { children, ...attr } = $props()
</script>

<button class="scratch-css-reset" {...attr}>
	{@render children?.()}
</button>

<style>
	button {
		display: flex;
		justify-content: center;
		align-items: center;

		padding: var(--space-1);
		height: var(--space-2);
		user-select: none;
		cursor: pointer;
	}
</style>
