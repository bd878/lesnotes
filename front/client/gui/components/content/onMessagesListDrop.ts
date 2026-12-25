import { messageIDType } from './onMessagesListDragStart'

async function onMessagesListDrop(elems, e: DragEvent) {
	e.preventDefault()
	if (!(e.target instanceof Element) || !e.dataTransfer) {
		return
	}

	const target = e.target.closest<HTMLLIElement>("li[data-message-id]")
	const id = Number(e.dataTransfer.getData(messageIDType))
	const next = Number(target?.dataset.messageId)
	if (!target?.draggable || !Number.isSafeInteger(id) || id <= 0 || !Number.isSafeInteger(next) || next <= 0) {
		return
	}

	const source = document.getElementById("list-" + id)
	const list = elems.messagesListElem
	if (!source?.draggable || !list.contains(source) || source.contains(target) || source.nextElementSibling === target) {
		return
	}

	list.ariaBusy = "true"
	try {
		const response = await fetch("/message/reorder", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({ id, next }),
		})

		if (response.status !== 204) {
			console.error("Failed to reorder message", response.status)
			return
		}
	} catch (error) {
		console.error("Failed to reorder message", error)
		return
	} finally {
		list.ariaBusy = "false"
	}

	if (source.parentElement !== target.parentElement) {
		updateParentCount(source.parentElement, -1)
		updateParentCount(target.parentElement, 1)
	}

	target.before(source)
}

function updateParentCount(list: HTMLElement, delta: number) {
	const parent = list.closest<HTMLLIElement>("li[data-message-id]")
	if (!parent) {
		return
	}

	const link = parent.querySelector<HTMLAnchorElement>(`a[data-message-count-id="${parent.dataset.messageId}"]`)
	const counter = link?.querySelector("span")
	if (!counter) {
		return
	}

	const count = Number(counter.textContent) + delta
	if (count === 0) {
		link.remove()
	} else {
		counter.textContent = String(count)
	}
}

export default onMessagesListDrop;
