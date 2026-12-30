import uploadFile from '../../../api/uploadFile';

async function onEditMessageFormSubmit(elems, e) {
	e.preventDefault()

	const fileIDs = new Set(elems.fileIDs)
	const savedFiles = new Set()

	for (const row of elems.filesListElem.children) {
		savedFiles.add(row.dataset.name)
	}

	for (const file of elems.filesInputElem.files) {
		if (!savedFiles.has(file.name)) continue

		const response = await uploadFile(file)
		if (response.error.error) {
			console.error("[onEditMessageFormSubmit]: cannot upload file:", response)
			return
		}

		fileIDs.add(response.ID)
	}

	elems.messageEditFormElem.file_ids.value = JSON.stringify(Array.from(fileIDs))
	elems.messageEditFormElem.submit()
}

export default onEditMessageFormSubmit
