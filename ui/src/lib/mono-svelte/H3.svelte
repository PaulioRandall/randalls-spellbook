<script>
	import styler from './styler.js'

	let {
		children, //
		...attr
	} = $props()

	let { classes, styles, unknown } = styler(attr)
</script>

<h3 class={classes} style={styles} {...unknown} class:mono--elem-h3={true}>
	{@render children?.()}
</h3>

<style>
	.mono--elem-h3 {
		font-size: var(--font-size-lg);
	}
</style>
