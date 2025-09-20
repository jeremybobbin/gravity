import React, {StrictMode, useState, useEffect, useRef, useCallback, useReducer} from 'react'
import ReactDOM from 'react-dom/client'

import Graph from './graph'

import * as Option from './option'

function size(object) {
	let n = 0
	for (let k in object) {
		n++
	}
	return n
}

function call({ strike, contract, underlying }) {
	if (!contract) {
		contract = 0
	}
	const n = underlying - strike
	console.log("contract", contract)
	return Math.max(n, -contract)
}

function put({ strike, contract, underlying }) {
	if (!contract) {
		contract = 0
	}
	const n = strike - underlying
	console.log("contract", contract)
	return Math.max(n, -contract)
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

	if (rows.length <= 0) {
		return null
	}

	for (let strike in chain) {
		const orders = chain[strike]

		rows[i++] = (
			<tr onClick={(e) => (e.preventDefault(), setStrike(strike))} key={strike}>
				<td>                 <a href="#"> ${(strike/1000.).toFixed(2)}          </a>            </td>
				<td> { orders[0] ? ( <a href="#"> ${(orders[0].price/1000.).toFixed(2)} </a> ) : null } </td>
				<td> { orders[1] ? ( <a href="#"> ${(orders[1].price/1000.).toFixed(2)} </a> ) : null } </td>
			</tr>
		)
	}


	return (
		<table className="text-end">
			<thead>
				<tr>
					<th>Strike</th>
					<th>Bid</th>
					<th>Ask</th>
				</tr>
			</thead>
			<tbody>
				{rows}
			</tbody>
		</table>
	)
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

const Leg = ({expiration, expirations, type, strike, position, setType, setStrike, setPosition}) => {
	let min, max
	if (size(expirations) > 0) {
		[min, max] = range(expirations)
	}

	if (expiration === null && !isNaN(min)) {
		setExpiration(min)
	}

	// <form onSubmit={e => e.preventDefault()} >
	return (
		<React.Fragment>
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
						Put (right to sell)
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
						Call (right to buy)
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
		</React.Fragment>
	)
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
	const [ticker,          setTicker]          = useState(option.ticker)
	const [position,        setPosition]        = useState(option.position)
	const [type,            setType]            = useState(option.type)
	const [expiration,      setExpiration]      = useState(option.expiration)
	const [strike,          setStrike]          = useState(option.strike)
	const [tickers,         setTickers]         = useState({})
	const [expirations,     setExpirations]     = useState(null)
	const [fetching,        setFetching]        = useState(false)
	const [chain,           setChain]           = useState({})
	const [underlyingPrice, setUnderlyingPrice] = useState(0)
	const [width,           setWidth]           = useState(window.innerWidth)
	const [height,          setHeight]          = useState(window.innerHeight)

	const [legs, dispatch] = useReducer((legs, {i, ...rest}) => {
		return [
			...legs.slice(0, i),
			{
				...legs[i],
				...rest
			}
			...(i+1 < legs.length ? legs.slice(i+1) : null),
		];
	}, []);


	const ref = useRef(null)
	const requests = {
		expirations: useRef(null),
		chains: useRef(null),
	}

	const resize = useCallback((e) => (
		setWidth(e.target.innerWidth),
		setHeight(e.target.innerHeight)
	), [setWidth, setHeight])

	useEffect(() => {
		window.addEventListener('resize', resize);
		return window.removeEventListener.bind(window, 'resize', resize)
	}, [resize]);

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

						const e = JSON.parse(r.current.responseText)
						setExpirations(e)
						resolve(e)
					} catch (e) {
						if (ref.current) {
							ref.current.setCustomValidity(e)
							reject(e)
						} else {
							reject("no handle on input")
						}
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
		console.log(`/nbbo/${ticker}`)
		fetch(`/nbbo/${ticker}`)
			.then(json)
			.then(r => {
				if (r[0]) {
					setUnderlyingPrice(r[0].price)
				} else if (r[1]) {
					setUnderlyingPrice(r[1].price)
				}
			})
	}, [type, ticker])

	useEffect(() => {
		if (expirations === null || size(expirations) <= 0) {
			return
		}

		if (size(chain) > 0) {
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

		r.current.open("GET", `/chains/${ticker}/${type ? "call" : "put" }/${fmt(expiration)}`, true)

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
			<form onSubmit={e => e.preventDefault()} >
				<div className="input-group mb-3" >
					<input
						className="form-control"
						value={ticker}
						ref={ref}
						name="ticker"
						type="text"
						list="tickers"
						aria-describedby="basic-addon1"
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
					<span class="input-group-text" id="basic-addon2">${(underlyingPrice/1000).toFixed(2)}</span>
				</div>

				<List
					id="tickers"
					items={tickers}
				/>

				<Leg
					expiration={expiration}
					expirations={expirations}
					position={position}
					setPosition={setPosition}
					type={type}
					strike={strike}
					setType={setType}
					setStrike={setStrike}
				/>
			</form>

			{(strike === 0 || !(strike in chain && chain[strike][position ? 1 : 0] !== null)) ? null : (
				<em>
					{position ? "long" : "short"  }            {" "}
					{type     ? "call" : "put"  }            {" "}
					on {ticker} at ${(strike/1000.).toFixed(2)} {" "}
					for ${(chain[strike][position ? 1 : 0].price/1000.).toFixed(2)}
				</em>
			)}
			<br />

			<Graph
				price={underlyingPrice}
				width={Math.min(width-16, height)}
				height={Math.min(width-16, height)}
				strike={strike}
				contract={(strike && chain[strike] && chain[strike][position ? 1 : 0]) ? chain[strike][position ? 1 : 0].price : null }
				position={position}
				fn={type ? call : put}
			/>
			<Table chain={chain} expiration={expiration} setStrike={setStrike} />
		</React.Fragment>
	)
}

const root = ReactDOM.createRoot(document.getElementById('root'))

root.render(
	<StrictMode>
		<Dashboard />
	</StrictMode>
)
