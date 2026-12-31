<script>
	import Element from './Element.svelte'

	let {
		src, //
		alt,
		...attr
	} = $props()
</script>

<Element {...attr} tag="img" {src} {alt} />
