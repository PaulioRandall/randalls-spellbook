<script>
	import { onMount } from 'svelte'
	import { goto } from '$app/navigation'
	import { Box, TextInput, Button, Paragraph } from '#mono-svelte'
	import FileInput from '#lib/FileInput.svelte'

	let separator = $state('/')
	let filename = $state('')
	let folder = $state('')
	let path = $derived(folder + separator + filename + '.sqlite')
	let error = $state('')

	function fetchSeparator() {
		return AppRequest('PathSeparator') //
			.then((s) => (separator = s))
			.catch(console.error)
	}

	function submit() {
		AppRequest('DoesFileExist', path) //
			.then(onFileCheckResult)
			.catch(console.error)
	}

	function onFileCheckResult(exists) {
		if (exists) {
			error = `File already exists: ${path}`
		} else {
			return newProject()
		}
	}

	function newProject() {
		return AppRequest('NewProject', path) //
			.then(console.log)
			.catch(console.error)
	}

	onMount(fetchSeparator)
</script>

<main>
	<Box gap2 fitView2>
		<FileInput type="folder" bind:value={folder} />

		<TextInput bind:value={filename} />
		<Paragraph>{path}</Paragraph>

		<Button onclick={submit}>Create</Button>

		{#if error}
			<Paragraph>
				[ERROR] {error}
			</Paragraph>
		{/if}
	</Box>
</main>
