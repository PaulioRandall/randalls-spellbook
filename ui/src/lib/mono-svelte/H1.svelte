<script>
	import Element from './Element.svelte'

	let {
		children, //
		...attr
	} = $props()
</script>

<Element tag="h1" {...attr} class="mono-h1">
	{@render children?.()}
</Element>

<style>
	:global(.mono-h1) {
		font-size: var(--font-size-2xl);
	}
</style>
