<script>
	import Element from './Element.svelte'

	let {
		children, //
		...attr
	} = $props()
</script>

<Element tag="p" {...attr}>
	{@render children?.()}
</Element>

<style>
</style>
