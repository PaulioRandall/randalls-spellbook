<script>
	import { Box, Button, TextInput, Paragraph } from '#mono-svelte'
	import FilePicker from './FilePicker.svelte'

	let { type, value = $bindable('') } = $props()

	let filePicker = null

	function openFilePicker() {
		filePicker.open()
	}
</script>

<Box col rowGap1>
	<Button onclick={openFilePicker}>Select {type}</Button>
	<Paragraph>{value}</Paragraph>
	<FilePicker bind:this={filePicker} {type} bind:value />
</Box>
