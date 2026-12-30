import autosaveMessage from './autosaveMessage';
import onFormSubmit from './onFormSubmit';
import onFilesListClick from './onFilesListClick';
import getByID from '../../scripts/getByID'

const elems = {
	form:      document.createElement("form"),
	input:     document.createElement("input"),
	textarea:  document.createElement("textarea"),

	get messageEditFormElem():       HTMLFormElement     { return getByID("edit-message-form",     this.form)   as HTMLFormElement },
	get filesListElem():             HTMLDivElement      { return getByID("files-list",            this.button) as HTMLDivElement },
	get filesInputElem():            HTMLInputElement    { return getByID("files-input",           this.input) as HTMLInputElement },
	get fileIDs():                   number[]            { return Array.from(this.filesListElem.querySelectorAll("[data-file-id]"), (file: HTMLElement) => Number(file.dataset.fileId)) },
}

function init() {
	elems.messageEditFormElem.addEventListener("input",  autosaveMessage(elems, elems.fileIDs))
	elems.messageEditFormElem.addEventListener("submit", e => onFormSubmit(elems, e))
	elems.filesListElem.addEventListener("click",        e => onFilesListClick(elems, e))
}

init()
