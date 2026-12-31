function onFileInputChange(elems, e) {
	for (const file of e.target.files) {
		elems.filesListElem.appendChild(createFilesListElement(file))
	}

	e.target.value = ""
}

export function selectedFiles(list: HTMLElement): File[] {
	const files: File[] = []

	for (const row of list.children) {
		if ("file" in row && row.file instanceof File) {
			files.push(row.file)
		}
	}

	return files
}

function createFilesListElement(file: File): HTMLDivElement {
	const elem = Object.assign(document.createElement("div"), { file })

	const textElem = document.createElement("span")
	const removeButton = document.createElement("button")

	removeButton.type = "button"
	removeButton.textContent = "X"
	removeButton.classList.add(...("cursor-pointer underline dark:hover:text-white hover:text-blue-600 mr-2").split(" "))

	removeButton.onclick = () => {
		elem.remove();
	}

	textElem.textContent = file.name
	textElem.classList.add(...("overflow-hidden dark:text-white text-ellipsis").split(" "))

	elem.classList.add(...("mb-2 overflow-hidden text-ellipsis".split(" ")))
	elem.appendChild(removeButton)
	elem.appendChild(textElem)

	return elem
}

export default onFileInputChange;
