<script>
	import styler from './styler.js'

	let {
		children, //
		...attr
	} = $props()

	let { classes, styles, unknown } = styler(attr)
</script>

<h1 class={classes} style={styles} {...unknown} class:mono--elem-h1={true}>
	{@render children?.()}
</h1>

<style>
	.mono--elem-h1 {
		font-size: var(--font-size-2xl);
	}
</style>
