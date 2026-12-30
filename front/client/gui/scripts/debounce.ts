function debounce(func, timeout) {
	let timer

	const debounced = (...args) => {
		clearTimeout(timer)
		timer = setTimeout(() => { func.apply(this, args); }, timeout);
	}

	debounced.cancel = () => clearTimeout(timer)

	return debounced
}

export default debounce