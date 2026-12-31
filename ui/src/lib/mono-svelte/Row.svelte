<script>
	import Element from './Element.svelte'

	let {
		children, //
		...attr
	} = $props()
</script>

<Element tag="div" class="mono-row" {...attr}>
	{@render children?.()}
</Element>

<style>
	:global(.mono-row) {
		display: flex;
		flex-direction: row;
	}
</style>
