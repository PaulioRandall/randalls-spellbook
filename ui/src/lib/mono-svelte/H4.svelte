<script>
	import Element from './Element.svelte'

	let {
		children, //
		...attr
	} = $props()
</script>

<Element tag="h4" {...attr} class="mono-h4">
	{@render children?.()}
</Element>

<style>
	:global(.mono-h4) {
		font-size: var(--font-size-md);
	}
</style>
