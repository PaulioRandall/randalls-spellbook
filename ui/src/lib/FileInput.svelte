<script>
	import { Col, Button, TextInput, Paragraph } from '#mono-svelte'
	import FilePicker from './FilePicker.svelte'

	let { type, value = $bindable('') } = $props()

	let filePicker = null

	function openFilePicker() {
		filePicker.open()
	}
</script>

<Col rowGap1>
	<Button onclick={openFilePicker}>Select {type}</Button>
	<Paragraph>{value}</Paragraph>
	<FilePicker bind:this={filePicker} {type} bind:value />
</Col>
