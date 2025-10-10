// AAPL211119

const MIN = 1 + 6
const MAX = MIN + 3

export function parse(s) {
	const option = {}

	if (s.length < MIN) {
		throw "too short"
	} else if (s.length > MAX) { // min + 1: longest ticker is 4 chars
		throw "too long"
	}

	const yymmdd = s.slice(s.length-6, s.length)

	const y = parseInt(yymmdd.slice(0, 2))
	const m = parseInt(yymmdd.slice(2, 4))
	const d = parseInt(yymmdd.slice(4, 6))

	if (isNaN(y) || isNaN(m) || isNaN(d)) {
		throw "could not parse strike price from option string"
	}

	option.expiration = new Date(y+2000, m-1, d)
	option.ticker = s.slice(0, s.length-6)

	return option
}

export function string({ticker, expiration, type, strike, position}) {
	if (expiration === null) {
		expiration = new Date(0)
	}

	const date = expiration.toISOString() // 2025-09-14T02:58:50.168Z
		.slice(2, 10)                 // 25-09-14
		.replace(/[^0-9]+/g, '')      // 250914

	return `${ticker}${date}`
}
