<script>
	import { onMount } from 'svelte'
	import { goto } from '$app/navigation'

	import Page from '#lib/Page.svelte'
	import Button from '#lib/Button.svelte'
	import Dropdown from '#lib/Dropdown.svelte'
	import Form from '#lib/Form.svelte'
	import TextInput from '#lib/TextInput.svelte'
	import FileInput from '#lib/FileInput.svelte'

	let mediaType = $state('video')
	let mediaTypeError = $state('')

	let name = $state('')
	let nameError = $state('')

	let description = $state('')
	let descriptionError = $state('')

	let pickedPath = $state('')
	let localPath = $state('')
	let localPathError = $state('')

	const mediaTypes = {
		video: 'Video',
	}

	function fileSelected(path) {
		console.log(path, name)

		if (!name.trim()) {
			// Filename only
			name = path.split(/[\/\\]/).pop()
			// Captical first letter
			name = name[0].toUpperCase() + name.slice(1)
		}
	}

	function submit() {
		if (!validateFields()) {
			return
		}

		const media = {
			MediaType: mediaType, //
			Name: name,
			Description: description,
			LocalPath: localPath,
		}

		AppRequest('Project.AddMedia', media)
			.then((media) => {
				goto(`/media/view?entity_id=${media.EntityId}`)
			})
			.catch(console.error)
	}

	function validateFields() {
		mediaType = mediaType.trim()
		name = name.trim()
		description = description.trim()
		localPath = localPath.trim()

		if (!mediaType) {
			mediaTypeError = 'Select a media type'
		} else if (!Object.hasOwn(mediaTypes, mediaType)) {
			mediaTypeError = 'Select a media type. The one provided is invalid.'
		} else {
			mediaTypeError = ''
		}

		if (!name) {
			nameError = 'Name the new media'
		} else {
			nameError = ''
		}

		if (!localPath) {
			localPathError = 'Select a media file'
		} else {
			localPathError = ''
		}

		return (
			!mediaTypeError && //
			!nameError &&
			!descriptionError &&
			!localPathError
		)
	}
</script>

{#snippet header()}
	<a href="/media">Cancel</a>
{/snippet}

<Page {header}>
	<Form>
		<Dropdown
			disabled
			label="Media type"
			name="media-type"
			bind:value={mediaType}
			error={mediaTypeError}
			options={mediaTypes} />

		<TextInput label="Name" name="name" bind:value={name} error={nameError} />

		<TextInput
			multiline
			label="Description"
			name="description"
			bind:value={description}
			error={descriptionError} />

		<FileInput
			label="Local path"
			name="local-path"
			bind:value={localPath}
			onPick={fileSelected}
			error={localPathError} />

		<Button type="submit" onclick={submit}>Submit</Button>
	</Form>
</Page>
