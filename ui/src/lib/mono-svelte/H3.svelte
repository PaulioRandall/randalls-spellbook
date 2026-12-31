<script>
	import Element from './Element.svelte'

	let {
		children, //
		...attr
	} = $props()
</script>

<Element tag="h3" {...attr} class="mono-h3">
	{@render children?.()}
</Element>

<style>
	:global(.mono-h3) {
		font-size: var(--font-size-lg);
	}
</style>
