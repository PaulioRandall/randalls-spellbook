<script>
	import { goto } from '$app/navigation'
	import { Box, Button } from '#mono-svelte'
	import FilePicker from '#lib/FilePicker.svelte'

	let openProjectFilePicker = null
	let path = $state('')

	function selectNewProjectFile() {
		goto('/new-project')
	}

	function selectExistingProjectFile() {
		openProjectFilePicker.open()
	}

	$effect(() => {
		if (path !== '') {
			AppRequest('OpenProject', path) //
				.then(printProjectInfo)
				.catch(console.error)
		}
	})

	function printProjectInfo() {
		return AppRequest('ProjectInfo') //
			.then(console.log)
			.catch(console.error)
	}
</script>

<main>
	<Box col fitView center gap2 pad2 relative>
		<Button onclick={selectNewProjectFile}>New Project</Button>
		<Button onclick={selectExistingProjectFile}>Open Project</Button>
	</Box>
	<FilePicker bind:this={openProjectFilePicker} bind:value={path} />
</main>
