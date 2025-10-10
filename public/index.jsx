import React, {StrictMode, useState, useEffect, useRef, useCallback, useReducer} from 'react'
import ReactDOM from 'react-dom/client'

import * as Option from './option'

function size(object) {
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

function call({ strike, contract, underlying }) {
	if (!contract) {
		contract = 0
	}
	return Math.max(underlying - strike, -contract)
}

function put({ strike, contract, underlying }) {
	if (!contract) {
		contract = 0
	}
	return Math.max(strike - underlying, -contract)
}

function numbers(canvas, price, width, height) {
	const ctx = canvas.getContext("2d");

	for (let i = 1; i < 12; i += 1) {
		const n = (i/12)*width
		const s = (((i/12)*price*2)/1000).toFixed(2)
		const m = ctx.measureText(s)

		ctx.fillText(s, n+3, (width/2)+m.actualBoundingBoxAscent+3)
	}

	ctx.stroke()

	return ((ctx, width, height) => {
		ctx.beginPath()
		for (let i = 1; i < 12; i += 1) {
			const n = (i/12)*width
			ctx.clearRect(n+4, width/2+4, (1/12)*width-5, 1/12*width-5)
		}
		ctx.closePath()
	}).bind(null, ctx, width, height)
}

function grid(canvas, width, height) {
	const ctx = canvas.getContext("2d");

	ctx.lineWidth = 1
	ctx.setLineDash([1, 2])

	ctx.beginPath()

	// horizontal -
	for (let i = 1; i < 12; i += 1) {
		if (i == 6) continue
		const n = (i/12)*width
		ctx.moveTo(0, n)
		ctx.lineTo(width, n)
	}

	// verticle |
	for (let i = 1; i < 12; i += 1) {
		if (i == 6) continue
		const n = (i/12)*width
		ctx.moveTo(n, 0)
		ctx.lineTo(n, height)
	}

	ctx.closePath()
	ctx.stroke()

	ctx.fillRect(0, width/2, width, 2);
	ctx.fillRect(1/2*width, 0, 2, width);

	return ctx.clearRect.bind(ctx, 0, 0, width, height)
}

export function Graph({legs, chain, price, width, height, fn, strikes}) {
	const [x, setX] = useState(0)
	const [y, setY] = useState(0)
	const canvas    = useRef(null)

	useEffect(() => {
		if (!canvas || !canvas.current || !legs) {
			return
		}

		const ctx = canvas.current.getContext("2d");

		ctx.beginPath()
		for (let strike in legs) {
			ctx.rect((strike/(price*2))*width, 0, 2, width);
		}
		const old = ctx.fillStyle
		ctx.fillStyle = 'blue';
		ctx.fill()
		ctx.fillStyle = 'black';
		ctx.closePath()

		return () => {
			for (let strike in legs) {
				ctx.clearRect((strike/(price*2))*width-1, 0, 4, height)
			}
		}
	}, [legs, width, height])

	useEffect(() => {
		if (!canvas.current) {
			return
		}

		const f = grid(canvas.current, width, height)
		const g = numbers(canvas.current, price, width, height)
		return () => { f(); g() }
	}, [width, height, price, legs])

	useEffect(() => {
		if (!canvas || !canvas.current || !legs || !price) {
			return
		}

		return numbers(canvas.current, price, width, height)
	}, [legs])

	// green shit
	useEffect(() => {
		if (!canvas.current || !legs || !price) {
			return
		}

		const ctx = canvas.current.getContext("2d");

		ctx.setLineDash([])
		ctx.strokeStyle = 'green';
		ctx.moveTo(0, 0)
		ctx.beginPath()

		for (let i = 0; i <= width; i += 1) {

			const n = i
			const underlying = (i/width)*2*price

			let m = 0

			for (const key in legs) {
				const { position, type } = legs[key]
				const i = (type ? 2 : 0) + (position ? 1 : 0)
				const { price,    size } = chain[strikes[key]][i]

				if (size <= 0) {
					continue
				}

				const strike = strikes[key]
				const net = (type ? call : put)({ strike, price, underlying })

				if (position) {
					m -= net
				} else {
					m += net
				}
			}

			m = (height/2) + ((m/(2*price))*height)

			if (n < 0 || n >= width || m < 0 || m >= height) {
				continue
			}

			ctx.lineTo(n, m)
		}

		ctx.stroke()
		ctx.closePath()
		ctx.strokeStyle = 'black';


		const f = grid(canvas.current, width, height)
		const g = numbers(canvas.current, price, width, height)
		return () => { f(); g() }
	}, [width, height, legs, fn])

	if (width === 0 || height === 0 || !legs) {
		return null
	}

	return (
		<React.Fragment>
			<em> {x}, </em>
			<em> {y.toFixed(0)}% </em>
			<br />
			<canvas
				onMouseMove={(e) => {
					const q = ((e.offsetX/width)*price*2)
					setX((q/1000).toFixed(2))
					setY((((height/2)-e.offsetY)/height)*200)
				}}
				ref={canvas}
				width={width}
				height={height}
			>
			</canvas>
		</React.Fragment>
	)

}

function ListInput({items, ...rest}) {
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

function Table({chain, expiration, strikes, addLeg}) {
	const rows = expiration ? new Array(size(chain)) : []

	let i = 0
	const onClick = ((strike, e) => {
		if (e) {
			e.preventDefault()
		}
		addLeg(strike)
	})

	if (rows.length <= 0) {
		return null
	}

	for (let i = 0; i < strikes.length; i++) {
		const strike = strikes[i]
		const orders = chain[strike]

		rows[i] = (
			<tr onClick={(e) => (e.preventDefault(), addLeg(i))} key={strike}>
				<td> <a href="#">    ${(strike/1000.).toFixed(2)}                </a> </td>
				<td>  { orders[0] ? "$" + (orders[0].price/1000.).toFixed(2) : null } </td>
				<td>  { orders[1] ? "$" + (orders[1].price/1000.).toFixed(2) : null } </td>
				<td>  { orders[2] ? "$" + (orders[2].price/1000.).toFixed(2) : null } </td>
				<td>  { orders[3] ? "$" + (orders[3].price/1000.).toFixed(2) : null } </td>
			</tr>
		)
	}


	return (
		<table className="text-end">
			<thead>
				<tr>
					<th>Strike</th>
					<th>Put Bid</th>
					<th>Put Ask</th>
					<th>Call Bid</th>
					<th>Call Ask</th>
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

function Leg({strikes, strike, type, position, setType, setPosition, remove, edit, onClick}) {
	return (
		<div
			onClick={onClick}
			className={"py-1"}
		>
			<button
				className="btn btn-primary me-2 mb-2"
				type="button"
				id="subtract"
				onClick={remove.bind(null, strike)}
			>
				-
			</button>

			<input
				inputmode="decimal"
				pattern="^\d*\.\d{2}$"
				type="number"
				step="0.25"
				min="0.50"
				value={(strikes[strike]/1000.).toFixed(2)}
				className="me-1"
				onChange={(e) => edit(strike, e.target.value*1000)}
			/>

			<label
				className="form-check-label"
				htmlFor="position"
			>
				<button
					className={"me-1 btn btn-" + (position ? "success" : "danger" )}
					type="button"
					id="position"
					onClick={(e) => setPosition(strike, !position)}
				>
					{position ? "LONG" : "SHORT"}
				</button>
			</label>
			<label
				className="form-check-label"
				htmlFor="type"
			>
				<button
					className={"me-1 btn btn-" + (type ? "success" : "danger" )}
					type="button"
					id="type"
					onClick={(e) => setType(strike, !type)}
				>
					{type ? "CALL" : "PUT"}
				</button>
			</label>

		</div>
	)
}

let option
try {
	option = Option.parse(Hash.get())
} catch (e) {
	option = {
		ticker: "",
		position: true,
		type: true,
		expiration: null,
		strike: 0,
	}
	console.log("error parsing hash", e)
}

const Dashboard = () => {
	const [ticker,          setTicker]          = useState(option.ticker)
	const [expiration,      setExpiration]      = useState(option.expiration)
	const [tickers,         setTickers]         = useState({})
	const [expirations,     setExpirations]     = useState(null)
	const [fetching,        setFetching]        = useState(false)
	const [chain,           setChain]           = useState({})
	const [strikes,         setStrikes]         = useState([])
	const [underlyingPrice, setUnderlyingPrice] = useState(0)
	const [width,           setWidth]           = useState(window.innerWidth)
	const [height,          setHeight]          = useState(window.innerHeight)

	const [legs,            setLegs]            = useState({})

	const ref = useRef(null)
	const requests = {
		expirations: useRef(null),
		chains: useRef(null),
	}

	const resize = useCallback((e) => (
		setWidth(e.target.innerWidth),
		setHeight(e.target.innerHeight)
	), [setWidth, setHeight])

	let min, max
	if (size(expirations) > 0) {
		[min, max] = range(expirations)
	}

	if (expiration === null && !isNaN(min)) {
		setExpiration(min)
	}

	useEffect(() => {
		window.addEventListener('resize', resize);
		return window.removeEventListener.bind(window, 'resize', resize)
	}, [resize]);

	// browser hash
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
		if (size(legs) <= 0) {
			return
		}

		let strike
		for (strike in legs) {
			break
		}

		let { type, position } = legs[strike]

		//const { type, position, strike } = legs[0]
		const s = Option.string({ticker, expiration, type, position, strike})
		if (s !== Hash.get()) {
			Hash.set(s)
		}
	}, [ticker, legs, expiration])


	// get all tickers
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

	// strike dates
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

				r.current.open("GET", `/expirations/${ticker}`, true)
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

	}, [ticker])

	// nbbo
	useEffect(() => {
		console.log(`LOG /nbbo/${ticker}`)
		if (!ticker || ticker === "") {
			return
		}

		fetch(`/nbbo/${ticker}`)
			.then(json)
			.then(r => {
				if (r[0]) {
					setUnderlyingPrice(r[0].price)
				} else if (r[1]) {
					setUnderlyingPrice(r[1].price)
				}
			})
	}, [ticker])

	// fetching chains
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

		r.current.open("GET", `/chains/${ticker}/${fmt(expiration)}`, true)

		r.current.onreadystatechange = function(e) {
			switch (r.current.readyState) {
			case 4: break
			default: return
			}

			if (r.current.responseText.length <= 0) {
				return
			}

			try {
				const body = JSON.parse(r.current.responseText)
				const array = Object.keys(body)
				array.sort()
				setChain(body)
				setStrikes(array)
			} catch (e) {
				console.log("error fetching expirations:", e, " - text:", r.current.responseText)
			} finally {
				r.current = null
				setFetching(false)
			}
		}

		r.current.send()
		setFetching(true)
	}, [ticker, expiration, expirations])

	const remove = useCallback((i) => {
		const { [i]: old, ...rest } = legs
		return setLegs(rest)
	}, [ legs ])

	const setType = useCallback((i, type) => setLegs({
		...legs,
		[i]: {
			...(legs[i]),
			type,
		}
	}), [ legs ])

	const setPosition = useCallback((i, position) => setLegs({
		...legs,
		[i]: {
			...(legs[i]),
			position,
		}
	}), [ legs ])

	const edit = useCallback((i, j) => {
		const {
			[i]: last,
			...rest
		} = legs

		if (strikes[i] > j && i > 0) {
			i--
		} else if (strikes[i] < j && i < strikes.length-1) {
			i++
		}

		setLegs({
			...rest,
			[i]: {
				position: true,
				type: true,
				...last,
			},
		})

	}, [ legs ])

	const addLeg = useCallback((i) => {
		const {
			[i]: last,
			...rest
		} = legs

		setLegs({
			...rest,
			[i]: {
				position: true,
				type: true,
				...last,
			},
		})

	}, [ legs, strikes ])
							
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

				<ListInput
					id="tickers"
					items={tickers}
				/>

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

				<br />

				{ Object.keys(legs).map((key) => (
					<React.Fragment>
						<Leg
							strike={key}
							strikes={strikes}
							type={legs[key].type}
							key={key}
							position={legs[key].position}
							remove={remove}
							edit={edit}
							setType={setType}
							setPosition={setPosition}
						/>
					</React.Fragment>
				)) }
			</form>

			<Graph
				price={underlyingPrice}
				width={Math.min(width-16, height)}
				height={Math.min(width-16, height)}
				chain={chain}
				strikes={strikes}
				legs={legs}
			/>

			<Table
				strikes={strikes}
				chain={chain}
				expiration={expiration}
				addLeg={addLeg}
			/>

		</React.Fragment>
	)
}

const root = ReactDOM.createRoot(document.getElementById('root'))

root.render(
	<StrictMode>
		<Dashboard />
	</StrictMode>
)
