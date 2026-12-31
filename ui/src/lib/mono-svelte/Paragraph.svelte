<script>
	import styler from './styler.js'

	let {
		children, //
		...attr
	} = $props()

	let { classes, styles, unknown } = styler(attr)
</script>

<p class={classes} style={styles} {...unknown}>
	{@render children?.()}
</p>
