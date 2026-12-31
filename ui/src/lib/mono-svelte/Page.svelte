<script>
	import Element from './Element.svelte'

	let {
		children, //
		...attr
	} = $props()
</script>

<main>
	<Element tag="div" class="content">
		{@render children?.()}
	</Element>
</main>

<style>
	main {
		margin: 0;
		padding: 0;
	}
</style>
