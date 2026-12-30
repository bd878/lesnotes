import uploadFile from './uploadFile'

export default async function uploadFiles(files: FileList, savedFiles: Set<string>) {
	const selected = Array.from(files).filter(file => savedFiles.has(file.name))
	const responses = await Promise.all(selected.map(uploadFile))
	const fileIDs = []

	for (const response of responses) {
		if (response.error.error) {
			return response
		}

		fileIDs.push(response.ID)
	}

	return { fileIDs, error: null }
}
