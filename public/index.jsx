import React, {StrictMode, useState, useEffect, useRef, useCallback} from 'react'
import ReactDOM from 'react-dom/client'

import * as Option from './option'

export function size(object) {
	let n = 0
	for (let k in object) {
		n++
	}
	return n
}

function fmt(date) {
	return (date ? date.toISOString().slice(0, 10) : "")
}

function json(r) {
	const { statusText } = r
	switch (r.status) {
	case 200:
		return r.json()
	case 204:
		throw { ...r, text: statusText}
	default:
		return r.json()
			.then(text => { throw {...r, text: text ? text : statusText } })
	}
}

function range(object) {
	const dates = [
		new Date(),
		new Date(0)
	]

	dates[0].setFullYear(dates[0].getFullYear() + 10)

	for (key in object) {
		const date = new Date(key)

		if (date.getTime() < dates[0].getTime()) {
			dates[0] = date
		}

		if (date.getTime() > dates[1].getTime()) {
			dates[1] = date
		}
	}

	return dates
}

function List({items, ...rest}) {
	const list = new Array(size(items))

	let i = 0
	for (item in items) {
		list[i++] = ((
			<option
				key={item}
				value={item}
			>{item}</option>
		))
	}

	return (
		<datalist {...rest}>
			{list}
		</datalist>
	)
}

function Table({chain, expiration, setStrike}) {
	const rows = expiration ? new Array(size(chain)) : []

	let i = 0
	const onClick = ((strike, e) => {
		if (e) {
			e.preventDefault()
		}
		setStrike(strike)
	})

	for (let strike in chain) {
		const aggregate = chain[strike]
		rows[i++] = (
			<tr onClick={(e) => (e.preventDefault(), setStrike(strike))} key={strike}>
				<td><a href="#"> ${(strike/100.).toFixed(2)}      </a></td>
				<td><a href="#"> ${(aggregate.o/100.).toFixed(2)} </a></td>
				<td><a href="#"> ${(aggregate.c/100.).toFixed(2)} </a></td>
				<td><a href="#"> ${(aggregate.h/100.).toFixed(2)} </a></td>
				<td><a href="#"> ${(aggregate.l/100.).toFixed(2)} </a></td>
				<td><a href="#"> {aggregate.t}                    </a></td>
				<td><a href="#"> {aggregate.v}                    </a></td>
				<td><a href="#"> {aggregate.vw}                   </a></td>
				<td><a href="#"> {aggregate.otc ? "yes" : "no"}   </a></td>
			</tr>
		)
	}


	if (rows.length <= 0) {
		return null
	} else {
		return (
			<table className="text-end">
				<thead>
					<tr>
						<th>Strike</th>
						<th>Open</th>
						<th>Close</th>
						<th>High</th>
						<th>Low</th>
						<th>Transactions</th>
						<th>Volume</th>
						<th>VW</th>
						<th>OTC</th>
					</tr>
				</thead>
				<tbody>
					{rows}
				</tbody>
			</table>
		)
	}
}

const Hash = {
	get: function() {
		let hash = window.location.hash
		if (hash.length > 0 && hash[0] == '#') {
			hash = hash.slice(1)
		}
		return decodeURI(hash)
	},
	set: function(h) {
		if (h === "" || h === null || h === undefined) {
			window.location.hash = ""
		} else if (h.length > 0 && h[0] == '#') {
			window.location.hash = "#" + encodeURI(h.slice(1))
		} else {
			window.location.hash = "#" + encodeURI(h)
		}
	},
	regex: /[+-]?[0-9]{0,3}\.[0-9]{0,20},[+-]?[0-9]{0,3}\.[0-9]{0,20}/
}

let option
try {
	option = Option.parse(Hash.get())
} catch (e) {
	option = {
		ticker: "",
		position: null,
		type: true,
		expiration: null,
		strike: 0,
	}
	console.log("error parsing hash", e)
}

const Dashboard = () => {
	const [ticker,      setTicker]      = useState(option.ticker)
	const [position,    setPosition]    = useState(option.position)
	const [type,        setType]        = useState(option.type)
	const [expiration,  setExpiration]  = useState(option.expiration)
	const [strike,      setStrike]      = useState(option.strike)

	const [tickers,     setTickers]     = useState({})
	const [expirations, setExpirations] = useState(null)
	const [fetching,    setFetching]    = useState(false)

	const [chain,       setChain]       = useState({})

	const ref = useRef(null)
	const requests = {
		expirations: useRef(null),
		chains: useRef(null),
	}

	let min, max
	if (size(expirations) > 0) {
		[min, max] = range(expirations)
	}

	if (expiration === null && !isNaN(min)) {
		setExpiration(min)
	}

	useEffect(() => {
		const fn = (event) => {
			try {
				const option = Option.parse(Hash.get())
			} catch (e) {
				console.log(e)
			}
		}

		window.addEventListener('hashchange', fn)
		return window.removeEventListener.bind(window, 'hashchange', fn)
	}, [])

	useEffect(() => {
		const s = Option.string({ticker, expiration, type, position, strike})
		if (s !== Hash.get()) {
			Hash.set(s)
		}
	}, [ticker, type, position, strike, expiration])


	useEffect(() => {
		const r = new XMLHttpRequest()
		r.open("GET", "/tickers", true)
		let i = 0

		r.onreadystatechange = function(e) {
			switch (r.readyState) {
			case 3: break
			default:
				return
			}

			const text = r.responseText.slice(i)
			if (text.length <= 0) {
				return
			}

			let lines = text.split('\n')
			if (lines.length <= 0) {
				return
			}

			if (text[text.length-1] === '\n' && lines[lines.length-1].length > 0) {
				i += text.length
			} else {
				i += text.length-lines[lines.length-1].length
				lines = lines.slice(0, lines.length-1)
			}

			setTickers(t => lines.reduce((acc, e) => (acc[e] = null, acc), t))
		}

		r.send()
	}, [])

	useEffect(() => {
		if (expiration !== null && expirations !== null)  {
			setExpiration(null)
		}

		if (ticker === "") {
			// no-op
		} else {
			ref.current.setCustomValidity("")

			const r = requests.expirations
			if (r.current) {
				r.current.abort()
				r.current = null
				setFetching(false)
			}

			const promise = new Promise((resolve, reject) => {
				r.current = new XMLHttpRequest()

				r.current.open("GET", `/expirations/${type ? "call" : "put" }/${ticker}`, true)
				r.current.onreadystatechange = function(e) {
					switch (r.current.readyState) {
					case 4: break
					default: return
					}

					if (r.current.responseText.length <= 0) {
						return
					}

					try {
						if (r.current.status < 200 || r.current.status >= 300) {
							reject(r.current.status)
						}
						setExpirations(JSON.parse(r.current.responseText))
					} catch (e) {
						if (ref.current) {
							ref.current.setCustomValidity(e)
						} else {
							console.log("no handle on input")
						}
						console.log("error fetching expirations:", e, " - text:", r.current.responseText)
					} finally {
						r.current = null
						setFetching(false)
						resolve()
					}
				}

				setFetching(true)
				r.current.send()
			})
			return () => {
				promise.then(() => {
					setExpirations({})
				})
			}
		}

	}, [type, ticker])

	useEffect(() => {
		if (expirations === null || size(expirations) <= 0) {
			return
		}

		if (size(chain) > 0) {
			console.log("size(chain)", size(chain), chain)
			setChain({})
		}
		let date = new Date()
		date.setDate(date.getDate() + 14)


		const r = requests.chains
		if (r.current) {
			r.current.abort()
			r.current = null
			setFetching(false)
		}

		r.current = new XMLHttpRequest()

		r.current.open("GET", `/chains/${type ? "call" : "put" }/${ticker}/${fmt(expiration)}`, true)

		r.current.onreadystatechange = function(e) {
			switch (r.current.readyState) {
			case 4: break
			default: return
			}

			if (r.current.responseText.length <= 0) {
				return
			}

			try {
				setChain(JSON.parse(r.current.responseText))
			} catch (e) {
				console.log("error fetching expirations:", e, " - text:", r.current.responseText)
			} finally {
				r.current = null
				setFetching(false)
			}
		}

		r.current.send()
		setFetching(true)
	}, [type, ticker, expiration, expirations])

	return (
		<React.Fragment>
			<div className="input-group" >
				<form onSubmit={e => e.preventDefault()} >
					<label htmlFor="search-input">
						<input
							className="form-control mb-3"
							value={ticker}
							ref={ref}
							name="ticker"
							type="text"
							list="tickers"
							onChange={(e) => {
								e.preventDefault()
								const v = e.target.value.toUpperCase()
									.replace(/^[^A-Z]+/g, '')
									.replace(/^[^A-Z:0-9\.]/g, '')
									.slice(0, 7)

								ref.current.value = v
								setTicker(v)
							}}
						/>
						<List
							id="tickers"
							items={tickers}
						/>
					</label>

					<fieldset>
						<div className="form-check">
							<label
								className="form-check-label"
								htmlFor="short"
							>
								<input
									className="form-check-input"
									id="short"
									name="direction"
									type="radio"
									value="short"
									checked={!position}
									onChange={() => setPosition(false)}
									onClick={() => setPosition(false)}
									required
								/>
								Short
							</label>
						</div>

						<div className="form-check">
							<label
								className="form-check-label"
								htmlFor="long"
							>
								<input
									className="form-check-input"
									id="long"
									name="direction"
									type="radio"
									value="long"
									checked={position}
									onChange={() => setPosition(true)}
									onClick={() => setPosition(true)}
								/>
								Long
							</label>
						</div>
					</fieldset>

					<fieldset>
						<div className="form-check">
							<label
								className="form-check-label"
								htmlFor="put"
							>
								<input
									className="form-check-input"
									id="put"
									name="type"
									value="put"
									type="radio"
									checked={!type}
									onClick={() => setType(false)}
									onChange={() => setType(false)}
								/>
								Put
							</label>
						</div>
						<div className="form-check">
							<label
								className="form-check-label"
								htmlFor="call"
							>
								<input
									className="form-check-input"
									id="call"
									name="type"
									value="call"
									type="radio"
									checked={type}
									onClick={() => setType(true)}
									onChange={() => setType(true)}
								/>
								Call
							</label>
						</div>
					</fieldset>

					<input
						type="date"
						id="start"
						name="trip-start"
						className="form-control mb-3"
						value={fmt(expiration)}
						onChange={(e) => {
							const n = Date.parse(e.target.value)
							setExpiration(new Date(n))
						}}
						min={fmt(min)}
						max={fmt(max)}
					/>
				</form>
			</div>

			<Table chain={chain} expiration={expiration} setStrike={setStrike} />

			{strike === 0  || !(strike in chain) ? null : (
				<em>{type ? "call" : "put"} {ticker} at ${(strike/100.).toFixed(2)} for {(chain[strike].h/100.).toFixed(2)}</em>
			)}
		</React.Fragment>
	)
}

const root = ReactDOM.createRoot(document.getElementById('root'))

root.render(
	<StrictMode>
		<Dashboard />
	</StrictMode>
)
