<script>
	import styler from './styler.js'

	let {
		children, //
		...attr
	} = $props()

	let { classes, styles, unknown } = styler(attr)
</script>

<h4 class={classes} style={styles} {...unknown} class:mono--elem-h4={true}>
	{@render children?.()}
</h4>

<style>
	.mono--elem-h4 {
		font-size: var(--font-size-md);
	}
</style>
