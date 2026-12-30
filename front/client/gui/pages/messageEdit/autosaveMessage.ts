import updateMessageForm from '../../../api/updateMessageForm'
import debounce from '../../scripts/debounce'

function autosaveMessage(elems, originalFileIDs) {
	const debouncedSave = debounce(save, 5000)

	elems.messageEditFormElem.addEventListener("submit", debouncedSave.cancel)

	return function autosave(e) {
		if (e.target !== elems.filesInputElem) {
			debouncedSave(elems, originalFileIDs)
		}
	}
}

async function save(elems, originalFileIDs) {
	const id = (elems.messageEditFormElem.elements.namedItem("id") || elems.input).value
	const name = (elems.messageEditFormElem.elements.namedItem("name") || elems.input).value
	const title = (elems.messageEditFormElem.elements.namedItem("title") || elems.input).value
	const text = (elems.messageEditFormElem.elements.namedItem("text") || elems.textarea).value

	try {
		const result = await updateMessageForm(id, text, title, name, originalFileIDs)
		if (result.error.error) {
			console.error(result.error)
		}
	} catch (e) {
		console.error(e)
	}
}

export default autosaveMessage
