<script>
	import Element from './Element.svelte'
	import MediaSvox from './MediaSvox.svelte'

	let {
		src, //
		type = '',
		svox = $bindable(),
		...attr
	} = $props()

	if (!svox) {
		svox = new MediaSvox()
	}

	function setSvox(node) {
		svox.setElement(node.parentNode)
		return svox.unsetElement
	}
</script>

<Element {...attr} tag="video" {src} {type} class="mono-video">
	<source {src} {type} use:setSvox />
	Unsupported video format '{type}'.
</Element>
