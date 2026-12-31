import { selectedFiles } from '../../components/content/onFileInputChange'
import uploadFiles from '../../../api/uploadFiles'

async function onEditMessageFormSubmit(elems) {
	const fileIDs = new Set(elems.fileIDs)
	const result = await uploadFiles(selectedFiles(elems.filesListElem))
	if (result.error) {
		console.error(result.error)
		return false
	}

	for (const id of result.fileIDs) {
		fileIDs.add(id)
	}

	elems.messageEditFormElem.file_ids.value = JSON.stringify(Array.from(fileIDs))
	elems.messageEditFormElem.submit()
	return true
}

export default onEditMessageFormSubmit
