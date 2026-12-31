<script>
	import styler from './styler.js'

	let {
		children, //
		...attr
	} = $props()

	let { classes, styles, unknown } = styler(attr)
</script>

<button
	class={classes}
	style={styles}
	{...unknown}
	class:mono-elem-button={true}>
	{@render children?.()}
</button>

<style>
	.mono-elem-button {
		display: flex;
		justify-content: center;
		align-items: center;

		border: var(--border-1);
		padding: var(--space-1);
		height: var(--space-2);
		user-select: none;

		background: var(--color-2);

		&:enabled {
			box-shadow: 0 0 3px 2px var(--color-3);
			cursor: pointer;
		}

		&:enabled:active {
			box-shadow: inset 0 0 3px 2px var(--color-4);
		}

		&:enabled:hover {
			color: var(--color-1);
			background: var(--color-3);
		}

		&:enabled:focus {
			color: var(--color-1);
			background: var(--color-4);
		}
	}
</style>
