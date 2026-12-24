export const messageIDType = "application/x-lesnotes-message-id"

function onMessagesListDragStart(elems, e: DragEvent) {
	if (!(e.target instanceof Element) || !e.dataTransfer) {
		return
	}

	if (elems.messagesListElem.ariaBusy === "true") {
		e.preventDefault()
		return
	}

	const source = e.target.closest<HTMLLIElement>("li[data-message-id]")
	if (!source?.draggable || !elems.messagesListElem.contains(source)) {
		return
	}

	const rect = source.getBoundingClientRect()
	e.dataTransfer.effectAllowed = "move"
	e.dataTransfer.setData(messageIDType, source.dataset.messageId)
	e.dataTransfer.setDragImage(source, e.clientX - rect.left, e.clientY - rect.top)
}

export default onMessagesListDragStart
