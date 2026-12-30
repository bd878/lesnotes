import uploadFiles from '../../../api/uploadFiles'

async function onEditMessageFormSubmit(elems, e) {
	e.preventDefault()

	const fileIDs = new Set(elems.fileIDs)
	const savedFiles = new Set<string>()

	for (const row of elems.filesListElem.children) {
		savedFiles.add(row.dataset.name)
	}

	const result = await uploadFiles(elems.filesInputElem.files, savedFiles)
	if (result.error) {
		console.error(result.error)
		return
	}

	for (const id of result.fileIDs) {
		fileIDs.add(id)
	}

	elems.messageEditFormElem.file_ids.value = JSON.stringify(Array.from(fileIDs))
	elems.messageEditFormElem.submit()
}

export default onEditMessageFormSubmit
