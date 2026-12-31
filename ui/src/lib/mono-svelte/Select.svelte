<script>
	let {
		options = [
			{
				label: 'No options!',
				value: '',
			},
		],
		option = $bindable(options[0]),
		value = $bindable(options[0].value),

		// --- Fit View ---
		fitView0,
		fitView1,
		fitView2,

		// --- Width ---
		width = undefined,
		minWidth = undefined,
		maxWidth = undefined,
		minViewWidth0,
		maxViewWidth0,
		minViewWidth1,
		maxViewWidth1,
		minViewWidth2,
		maxViewWidth2,

		// --- Height ---
		height = undefined,
		minHeight = undefined,
		maxHeight = undefined,
		minViewHeight0,
		maxViewHeight0,
		minViewHeight1,
		maxViewHeight1,
		maxViewHeight2,
		minViewHeight2,

		// --- Margin ---
		margin05,
		margin1,
		marginLeft05,
		marginRigth05,
		marginTop05,
		marginBottom05,
		marginLeft1,
		marginRight1,
		marginTop1,
		marginBottom1,

		// --- Padding ---
		pad05,
		pad1,
		padLeft05,
		padRigth05,
		padTop05,
		padBottom05,
		padLeft1,
		padRight1,
		padTop1,
		padBottom1,

		// --- Gap ---
		gap05,
		gap1,
		gap2,
		rowGap05,
		rowGap1,
		rowGap2,
		colGap05,
		colGap1,
		colGap2,

		// --- Flex ---
		flexGrow,
		flexShrink,
		flexWrap,
		justifyBetween,
		justifyAround,
		justifyEvenly,
		justifyCenter,
		justifyLeft,
		justifyRight,
		alignBaseline,
		alignCenter,
		alignLeft,
		alignRight,

		// --- Text ---
		textLeft,
		textRight,
		textCenter,
		textJustify,
		textIndent,

		// --- Border ---
		border0,
		border1,

		// --- Position ---
		positionRelative,
		positionAbsolute,
		positionLeft = undefined,
		positionRight = undefined,
		positionTop = undefined,
		positionBottom = undefined,

		...attr
	} = $props()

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
	{onchange}
	bind:value
	class="mono-select"
	class:mono-fit-view-0={fitView0}
	class:mono-fit-view-1={fitView1}
	class:mono-fit-view-2={fitView2}
	style:width
	style:min-width={minWidth}
	style:max-width={maxWidth}
	class:mono-min-view-width-0={minViewWidth0}
	class:mono-max-view-width-0={maxViewWidth0}
	class:mono-min-view-width-1={minViewWidth1}
	class:mono-max-view-width-1={maxViewWidth1}
	class:mono-min-view-width-2={minViewWidth2}
	class:mono-max-view-width-2={maxViewWidth2}
	style:height
	style:min-height={minHeight}
	style:max-height={maxHeight}
	class:mono-min-view-height-0={minViewHeight0}
	class:mono-max-view-height-0={maxViewHeight0}
	class:mono-min-view-height-1={minViewHeight1}
	class:mono-max-view-height-1={maxViewHeight1}
	class:mono-min-view-height-2={minViewHeight2}
	class:mono-max-view-height-2={maxViewHeight2}
	class:mono-margin-0_5={margin05}
	class:mono-margin-1={margin1}
	class:mono-margin-left-0_5={marginLeft05}
	class:mono-margin-right-0_5={marginRigth05}
	class:mono-margin-top-0_5={marginTop05}
	class:mono-margin-bottom-0_5={marginBottom05}
	class:mono-margin-left-1={marginLeft1}
	class:mono-margin-right-1={marginRight1}
	class:mono-margin-top-1={marginTop1}
	class:mono-margin-bottom-1={marginBottom1}
	class:mono-pad-0_5={pad05}
	class:mono-pad-1={pad1}
	class:mono-pad-left-0_5={padLeft05}
	class:mono-pad-right-0_5={padRigth05}
	class:mono-pad-top-0_5={padTop05}
	class:mono-pad-bottom-0_5={padBottom05}
	class:mono-pad-left-1={padLeft1}
	class:mono-pad-right-1={padRight1}
	class:mono-pad-top-1={padTop1}
	class:mono-pad-bottom-1={padBottom1}
	class:mono-gap-row-05={gap05 || rowGap05}
	class:mono-gap-row-1={gap1 || rowGap1}
	class:mono-gap-row-2={gap2 || rowGap2}
	class:mono-gap-col-05={gap05 || colGap05}
	class:mono-gap-col-1={gap1 || colGap1}
	class:mono-gap-col-2={gap2 || colGap2}
	class:mono-flex-grow={flexGrow}
	class:mono-flex-shrink={flexShrink}
	class:mono-flex-wrap={flexWrap}
	class:mono-justify-space-between={justifyBetween}
	class:mono-justify-space-around={justifyAround}
	class:mono-justify-space-evenly={justifyEvenly}
	class:mono-justify-center={justifyCenter}
	class:mono-justify-left={justifyLeft}
	class:mono-justify-right={justifyRight}
	class:mono-align-baseline={alignBaseline}
	class:mono-align-center={alignCenter}
	class:mono-align-left={alignLeft}
	class:mono-align-right={alignRight}
	class:mono-text-align-left={textLeft}
	class:mono-text-align-right={textRight}
	class:mono-text-align-center={textCenter}
	class:mono-text-align-justify={textJustify}
	class:mono-text-indent={textIndent}
	class:mono-border-0={border0}
	class:mono-border-1={border1}
	class:mono-position-relative={positionRelative}
	class:mono-position-absolute={positionAbsolute}
	style:left={positionLeft}
	style:right={positionRight}
	style:top={positionTop}
	style:bottom={positionBottom}
	{...attr}>
	{#each options as { value, label }, i (value)}
		<option class="mono-option" selected={i === 0} {value}>{label}</option>
	{/each}
</select>

<style>
	.mono-select {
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
</style>
