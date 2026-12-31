export default function (props, ...customClasses) {
	const classes = []
	const styles = {}
	const unknown = {}

	for (const name in props) {
		applyProp(classes, styles, unknown, name, props[name])
	}

	classes.push(...customClasses)

	return {
		class: classes.join(' '),
		style: mapStylesToCSS(styles),
		unknown: unknown,
	}
}

function mapStylesToCSS(styles) {
	let css = ''

	for (const name in styles) {
		css += name + ': ' + styles[name] + '; '
	}

	return css
}

function applyProp(classes, styles, unknown, name, value) {
	switch (name) {
		// --- Fit View ---
		case 'fitView':
		case 'fitView0':
			return classes.push(
				'mono-min-view-width-0', //
				'mono-max-view-width-0',
				'mono-min-view-height-0',
				'mono-max-view-height-0'
			)
		case 'fitView1':
			return classes.push(
				'mono-min-view-width-1', //
				'mono-max-view-width-1',
				'mono-min-view-height-1',
				'mono-max-view-height-1'
			)
		case 'fitView2':
			return classes.push(
				'mono-min-view-width-2', //
				'mono-max-view-width-2',
				'mono-min-view-height-2',
				'mono-max-view-height-2'
			)

		// --- Fit View Width ---
		case 'fitViewWidth':
		case 'fitViewWidth0':
			return classes.push(
				'mono-min-view-width-0', //
				'mono-max-view-width-0'
			)
		case 'fitViewWidth1':
			return classes.push(
				'mono-min-view-width-1', //
				'mono-max-view-width-1'
			)
		case 'fitViewWidth2':
			return classes.push(
				'mono-min-view-width-2', //
				'mono-max-view-width-2'
			)

		// --- Fit View Height ---
		case 'fitViewHeight':
		case 'fitViewHeight0':
			return classes.push(
				'mono-min-view-height-0', //
				'mono-max-view-height-0'
			)
		case 'fitViewHeight1':
			return classes.push(
				'mono-min-view-height-1', //
				'mono-max-view-height-1'
			)
		case 'fitViewHeight2':
			return classes.push(
				'mono-min-view-height-2', //
				'mono-max-view-height-2'
			)

		// --- Min View Width ---
		case 'minViewWidth':
		case 'minViewWidth0':
			return classes.push('mono-min-view-width-0')
		case 'minViewWidth1':
			return classes.push('mono-min-view-width-1')
		case 'minViewWidth2':
			return classes.push('mono-min-view-width-2')

		// --- Max View Width ---
		case 'maxViewWidth':
		case 'maxViewWidth0':
			return classes.push('mono-max-view-width-0')
		case 'maxViewWidth1':
			return classes.push('mono-max-view-width-1')
		case 'maxViewWidth2':
			return classes.push('mono-max-view-width-2')

		// --- Min View Height ---
		case 'minViewHeight':
		case 'minViewHeight0':
			return classes.push('mono-min-view-height-0')
		case 'minViewHeight1':
			return classes.push('mono-min-view-height-1')
		case 'minViewHeight2':
			return classes.push('mono-min-view-height-2')

		// --- Max View Height ---
		case 'maxViewHeight':
		case 'maxViewHeight0':
			return classes.push('mono-max-view-height-0')
		case 'maxViewHeight1':
			return classes.push('mono-max-view-height-1')
		case 'maxViewHeight2':
			return classes.push('mono-max-view-height-2')

		// --- Margin 0.5 ---
		case 'margin0_5':
			return classes.push(
				'mono-margin-left-0_5', //
				'mono-margin-right-0_5',
				'mono-margin-top-0_5',
				'mono-margin-bottom-0_5'
			)
		case 'marginLeft0_5':
			return classes.push('mono-margin-left-0_5')
		case 'marginRight0_5':
			return classes.push('mono-margin-right-0_5')
		case 'marginTop0_5':
			return classes.push('mono-margin-top-0_5')
		case 'marginBottom0_5':
			return classes.push('mono-margin-bottom-0_5')

		// --- Margin 1 ---
		case 'margin1':
			return classes.push(
				'mono-margin-left-1', //
				'mono-margin-right-1',
				'mono-margin-top-1',
				'mono-margin-bottom-1'
			)
		case 'marginLeft1':
			return classes.push('mono-margin-left-1')
		case 'marginRight1':
			return classes.push('mono-margin-right-1')
		case 'marginTop1':
			return classes.push('mono-margin-top-1')
		case 'marginBottom1':
			return classes.push('mono-margin-bottom-1')

		// --- Margin 2 ---
		case 'margin2':
			return classes.push(
				'mono-margin-left-2', //
				'mono-margin-right-2',
				'mono-margin-top-2',
				'mono-margin-bottom-2'
			)
		case 'marginLeft2':
			return classes.push('mono-margin-left-2')
		case 'marginRight2':
			return classes.push('mono-margin-right-2')
		case 'marginTop2':
			return classes.push('mono-margin-top-2')
		case 'marginBottom2':
			return classes.push('mono-margin-bottom-2')

		// --- Pad 0.5 ---
		case 'pad0_5':
			return classes.push(
				'mono-pad-left-0_5', //
				'mono-pad-right-0_5',
				'mono-pad-top-0_5',
				'mono-pad-bottom-0_5'
			)
		case 'padLeft0_5':
			return classes.push('mono-pad-left-0_5')
		case 'padRight0_5':
			return classes.push('mono-pad-right-0_5')
		case 'padTop0_5':
			return classes.push('mono-pad-top-0_5')
		case 'padBottom0_5':
			return classes.push('mono-pad-bottom-0_5')

		// --- Pad 1 ---
		case 'pad1':
			return classes.push(
				'mono-pad-left-1', //
				'mono-pad-right-1',
				'mono-pad-top-1',
				'mono-pad-bottom-1'
			)
		case 'padLeft1':
			return classes.push('mono-pad-left-1')
		case 'padRight1':
			return classes.push('mono-pad-right-1')
		case 'padTop1':
			return classes.push('mono-pad-top-1')
		case 'padBottom1':
			return classes.push('mono-pad-bottom-1')

		// --- Pad 2 ---
		case 'pad2':
			return classes.push(
				'mono-pad-left-2', //
				'mono-pad-right-2',
				'mono-pad-top-2',
				'mono-pad-bottom-2'
			)
		case 'padLeft2':
			return classes.push('mono-pad-left-2')
		case 'padRight2':
			return classes.push('mono-pad-right-2')
		case 'padTop2':
			return classes.push('mono-pad-top-2')
		case 'padBottom2':
			return classes.push('mono-pad-bottom-2')

		// --- Gap 0.5 ---
		case 'gap0_5':
			return classes.push(
				'mono-gap-row-0_5', //
				'mono-gap-col-0_5'
			)
		case 'gapRow0_5':
			return classes.push('mono-gap-row-0_5')
		case 'gapCol0_5':
			return classes.push('mono-gap-col-0_5')

		// --- Gap 1 ---
		case 'gap1':
			return classes.push(
				'mono-gap-row-1', //
				'mono-gap-col-1'
			)
		case 'gapRow1':
			return classes.push('mono-gap-row-1')
		case 'gapCol1':
			return classes.push('mono-gap-col-1')

		// --- Gap 2 ---
		case 'gap2':
			return classes.push(
				'mono-gap-row-2', //
				'mono-gap-col-2'
			)
		case 'gapRow2':
			return classes.push('mono-gap-row-2')
		case 'gapCol2':
			return classes.push('mono-gap-col-2')

		// --- Flex ---
		case 'grow':
			return classes.push('mono-flex-grow')
		case 'shrink':
			return classes.push('mono-flex-shrink')
		case 'wrap':
			return classes.push('mono-flex-wrap')
		case 'center':
			return classes.push('mono-justify-center', 'mono-align-center')

		// --- Justify Content ---
		case 'justifyBetween':
			return classes.push('mono-justify-space-between')
		case 'justifyAround':
			return classes.push('mono-justify-space-around')
		case 'justifyEvenly':
			return classes.push('mono-justify-space-evenly')
		case 'justifyStart':
			return classes.push('mono-justify-start')
		case 'justifyCenter':
			return classes.push('mono-justify-center')
		case 'justifyEnd':
			return classes.push('mono-justify-end')

		// --- Align Items ---
		case 'alignBaseline':
			return classes.push('mono-align-baseline')
		case 'alignStart':
			return classes.push('mono-align-start')
		case 'alignCenter':
			return classes.push('mono-align-center')
		case 'alignEnd':
			return classes.push('mono-align-end')

		// --- Position ---

		// --- Align Text ---

		// --- Border ---

		// --- Box Shadow ---

		// --- Fit Box --- (Fits to its parent box)

		default:
			unknown[name] = value
	}
}
