<script>
	import styler from './styler.js'

	let {
		src, //
		alt = undefined,
		fill,
		contain,
		cover,
		scaleDown,
		...attr
	} = $props()

	let { classes, styles, unknown } = styler(attr)
</script>

<img
	{src}
	{alt}
	class={classes}
	style={styles}
	class:mono-elem-image={true}
	class:mono-elem-image-fill={fill}
	class:mono-elem-image-cover={cover}
	class:mono-elem-image-contain={contain}
	class:mono-elem-image-scale-down={scaleDown}
	{...unknown} />

<style>
	.mono-elem-image {
		width: 100%;
		height: 100%;
	}

	.mono-elem-image-fill {
		object-fit: fill;
	}

	.mono-elem-image-cover {
		object-fit: cover;
	}

	.mono-elem-image-contain {
		object-fit: contain;
	}

	.mono-elem-image-scale-down {
		object-fit: scale-down;
	}
</style>
