<script>
	import styler from './styler.js'

	let {
		children, //
		col,
		row,
		...attr
	} = $props()

	let styles = styler(attr)
</script>

<div
	class={styles.class}
	style={styles.style}
	{...styles.unknown}
	class:mono-elem-box={true}
	class:mono-elem-box-row={row}
	class:mono-elem-box-col={col}>
	{@render children?.()}
</div>

<style>
	.mono-elem-box {
		display: flex;
	}

	.mono-elem-box-row {
		flex-direction: row;
	}

	.mono-elem-box-col {
		flex-direction: column;
	}
</style>
