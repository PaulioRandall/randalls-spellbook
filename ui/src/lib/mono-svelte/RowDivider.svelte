<script>
	let {
		white,
		lightGrey,
		grey,
		darkGrey,
		black, //
	} = $props()
</script>

<div
	class="mono-row-divider"
	class:border-color-white={white}
	class:border-color-light-grey={lightGrey}
	class:border-color-grey={grey}
	class:border-color-dark-grey={darkGrey}
	class:border-color-black={black}>
</div>

<style>
	.mono-row-divider {
		border-bottom: 2px solid var(--color-3);
		margin: 0 var(--space-2);
	}

	.border-color-white {
		border-color: var(--color-1);
	}

	.border-color-light-grey {
		border-color: var(--color-2);
	}

	.border-color-grey {
		border-color: var(--color-3);
	}

	.border-color-dark-grey {
		border-color: var(--color-4);
	}

	.border-color-black {
		border-color: var(--color-5);
	}
</style>
