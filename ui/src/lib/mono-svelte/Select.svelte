<script>
	import styler from './styler.js'

	let {
		options = [
			{
				label: 'No options!',
				value: '',
			},
		],
		option = $bindable(options[0]),
		value = $bindable(options[0].value),
		...attr
	} = $props()

	let { classes, styles, unknown } = styler(attr)

	setOption(value)

	function onchange(node) {
		setOption(node.target.value)
	}

	function setOption(value) {
		for (const op of options) {
			if (op.value === value) {
				option = op
				return
			}
		}
	}
</script>

<select
	class={classes}
	style={styles}
	{...unknown}
	{onchange}
	bind:value
	class:mono-elem-select={true}>
	{#each options as { value, label }, i (value)}
		<option class="mono-elem-option" selected={i === 0} {value}>{label}</option>
	{/each}
</select>

<style>
	.mono-elem-select {
		margin: 0;
		padding: 0 var(--space-0_5);
		height: var(--space-2_5);

		background: var(--color-1);
		outline: var(--border-blur);

		font-size: var(--font-size-md);
		font-family: var(--font-family-nunito);

		&:enabled {
			box-shadow: 0 0 3px 2px var(--color-3);
		}

		&:enabled:hover {
			background: var(--color-2);
		}

		&:enabled:focus {
			color: var(--color-1);
			background: var(--color-4);
			outline: var(--border-1);
			box-shadow: inset 0 0 3px 2px var(--color-4);
		}
	}

	.mono-elem-option {
	}
</style>
