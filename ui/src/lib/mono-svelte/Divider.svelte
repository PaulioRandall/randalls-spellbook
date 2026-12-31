<script>
	import styler from './styler.js'

	let {
		children, //
		row = true,
		col,
		white,
		lightGrey,
		grey,
		darkGrey,
		black,
		...attr
	} = $props()

	let { classes, styles, unknown } = styler(attr)
</script>

<div
	class={classes}
	style={styles}
	{...unknown}
	class:mono-elem-divider-row={row && !col}
	class:mono-elem-divider-col={col}
	class:mono-elem-divider-white={white}
	class:mono-elem-divider-light-grey={lightGrey}
	class:mono-elem-divider-grey={grey}
	class:mono-elem-divider-dark-grey={darkGrey}
	class:mono-elem-divider-black={black}>
	&nbsp;
</div>

<style>
	.mono-elem-divider-row {
		border-bottom: 2px solid var(--color-3);
		margin: var(--space-2) 0;
		height: 2px;
		width: 100%;
	}

	.mono-elem-divider-col {
		border-right: 2px solid var(--color-3);
		margin: 0 var(--space-2);
		width: 2px;
		height: 100%;
	}

	.mono-elem-divider-white {
		border-color: var(--color-1);
	}

	.mono-elem-divider-light-grey {
		border-color: var(--color-2);
	}

	.mono-elem-divider-grey {
		border-color: var(--color-3);
	}

	.mono-elem-divider-dark-grey {
		border-color: var(--color-4);
	}

	.mono-elem-divider-black {
		border-color: var(--color-5);
	}
</style>
