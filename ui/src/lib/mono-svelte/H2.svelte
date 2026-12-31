<script>
	import styler from './styler.js'

	let {
		children, //
		...attr
	} = $props()

	let { classes, styles, unknown } = styler(attr)
</script>

<h2 class={classes} style={styles} {...unknown} class:mono--elem-h2={true}>
	{@render children?.()}
</h2>

<style>
	.mono--elem-h2 {
		font-size: var(--font-size-xl);
	}
</style>
