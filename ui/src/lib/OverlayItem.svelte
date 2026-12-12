<script>
	let {
		children,
		top = true,
		bottom = false,
		yCenter = false,
		left = true,
		right = false,
		xCenter = false,
	} = $props()

	// svelte-ignore non_reactive_update
	let xClass = 'x-left'

	// svelte-ignore non_reactive_update
	let yClass = 'y-top'

	// svelte-ignore state_referenced_locally
	if (right) {
		xClass = 'x-right'
	}

	// svelte-ignore state_referenced_locally
	if (xCenter) {
		xClass = 'x-center'
	}

	// svelte-ignore state_referenced_locally
	if (bottom) {
		yClass = 'y-bottom'
	}

	// svelte-ignore state_referenced_locally
	if (yCenter) {
		yClass = 'y-center'
	}
</script>

<div class="overlay-item {xClass} {yClass}">
	{@render children?.()}
</div>

<style>
	.overlay-item {
		position: absolute;
		--pad: 1rem;

		pointer-events: auto;
	}

	.y-top {
		top: var(--pad);
	}

	.y-bottom {
		bottom: var(--pad);
	}

	.y-center {
		top: 50%;
		transform: translateY(-50%);
	}

	.x-left {
		left: var(--pad);
	}

	.x-right {
		right: var(--pad);
	}

	.x-center {
		left: 50%;
		transform: translateX(-50%);
	}
</style>
