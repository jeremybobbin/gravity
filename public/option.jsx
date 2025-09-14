// AAPL211119C00085000

const MIN = 1 + 6 + 1 + 8 + 1
const MAX = MIN + 3

export function parse(s) {
	const option = {}

	if (s.length < MIN) {
		throw "too short"
	} else if (s.length > MAX) { // min + 1: longest ticker is 4 chars
		throw "too long"
	}

	switch (s[s.length-1]) {
	case 'L':
		option.position = true
		break
	case 'S':
		option.position = false
		break
	default:
		throw "failed to parse option position"
	}

	option.strike = parseInt(s.slice(s.length-9, s.length-1))

	if (isNaN(option.strike)) {
		throw "could not parse strike price from option string"
	}

	switch (s.slice(s.length-10, s.length-9)) {
	case 'C':
		option.type = true
		break
	case 'P':
		option.type = false
		break
	default:
		throw "failed to parse option type"
	}

	const yymmdd = s.slice(s.length-16, s.length-10)

	const y = parseInt(yymmdd.slice(0, 2))
	const m = parseInt(yymmdd.slice(2, 4))
	const d = parseInt(yymmdd.slice(4, 6))

	if (isNaN(y) || isNaN(m) || isNaN(d)) {
		throw "could not parse strike price from option string"
	}

	option.expiration = new Date(y+2000, m-1, d)
	option.ticker = s.slice(0, s.length-16)

	return option
}

export function string({ticker, expiration, type, strike, position}) {
	if (expiration === null) {
		expiration = new Date(0)
	}

	const date = expiration.toISOString() // 2025-09-14T02:58:50.168Z
		.slice(2, 10)                 // 25-09-14
		.replace(/[^0-9]+/g, '')      // 250914

	return `${ticker}${date}${type ? "C" : "P" }${String(strike).padStart(8, '0')}${position ? "L" : "S" }`
}
