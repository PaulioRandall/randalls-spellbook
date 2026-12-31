<script>
	import Element from './Element.svelte'

	let {
		children, //
		...attr
	} = $props()
</script>

<Element {...attr} tag="div" class="mono-col">
	{@render children?.()}
</Element>

<style>
	:global(.mono-col) {
		display: flex;
		flex-direction: column;
	}
</style>
