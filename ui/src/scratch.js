Go.FrontendOn = function (address, handler) {
	if (typeof handler !== 'function') {
		throw new Error('Frontend handler must be a function: ' + address)
	}

	if (Go._frontendHandlers.has(address)) {
		throw new Error('Frontend handler already exists for address: ' + address)
	}

	Go._frontendHandlers.set(address, handler)
}

Go.FrontendOff = function (address, handler) {
	Go._frontendHandlers.delete(address)
}

Go.Frontend = function (address, ...args) {
	return Go._frontend(address, args)
}

Go._frontend = function (address, args) {
	const handler = Go._frontendHandlers.get(address)

	if (!handler) {
		throw new Error('No frontend handler at address: ' + address)
	}

	return handler(...args)
}
