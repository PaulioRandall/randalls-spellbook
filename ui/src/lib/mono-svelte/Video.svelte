<script>
	import styler from './styler.js'
	import MediaSvox from './MediaSvox.svelte'

	let {
		src, //
		type = '',
		svox = $bindable(),
		...attr
	} = $props()

	let { classes, styles, unknown } = styler(attr)

	if (!svox) {
		svox = new MediaSvox()
	}

	function setSvox(node) {
		svox.setElement(node.parentNode)
		return svox.unsetElement
	}
</script>

<video class={classes} style={styles} {...unknown}>
	<source {src} {type} use:setSvox />
	Unsupported video format '{type}'.
</video>
