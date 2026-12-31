<script>
	import Element from './Element.svelte'

	let {
		children, //
		...attr
	} = $props()
</script>

<Element tag="h2" {...attr} class="mono-h2">
	{@render children?.()}
</Element>

<style>
	:global(.mono-h2) {
		font-size: var(--font-size-xl);
	}
</style>
