import uploadFiles from '../../../api/uploadFiles'

async function onNewMessageFormSubmit(elems, e) {
	e.preventDefault()

	if (either(elems.newMessageFormElem.text, elems.filesInputElem.files.length > 0)) {
		console.error("[onFormSubmit]: either text of file must be present")
		return
	}

	const savedFiles = new Set<string>()

	for (const row of elems.filesListElem.children) {
		savedFiles.add(row.dataset.name)
	}

	const result = await uploadFiles(elems.filesInputElem.files, savedFiles)
	if (result.error) {
		console.error(result.error)
		return
	}

	elems.newMessageFormElem.file_ids.value = JSON.stringify(result.fileIDs)
	elems.newMessageFormElem.submit()
}

function either(st1: boolean, st2: boolean): boolean {
	return (!st1 && !st2)
}

export default onNewMessageFormSubmit
