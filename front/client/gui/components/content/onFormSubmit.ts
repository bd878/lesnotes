import { selectedFiles } from './onFileInputChange'
import uploadFiles from '../../../api/uploadFiles'

async function onNewMessageFormSubmit(elems, e) {
	e.preventDefault()

	const form = elems.newMessageFormElem
	const files = selectedFiles(elems.filesListElem)

	if (!form.elements.namedItem("title").value && !form.elements.namedItem("text").value && files.length === 0) {
		console.error("[onFormSubmit]: title, text or file required")
		return
	}

	const result = await uploadFiles(files)
	if (result.error) {
		console.error(result.error)
		return
	}

	form.file_ids.value = JSON.stringify(result.fileIDs)
	form.submit()
}

export default onNewMessageFormSubmit
