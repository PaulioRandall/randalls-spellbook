<script>
	let {
		children, //
		x,
		y,
	} = $props()
</script>

<div class="mono-dropdown-tooltip">
	{@render children?.()}
</div>

<style>
	.mono-dropdown-tooltip {
		position: absolute;
	}
</style>
