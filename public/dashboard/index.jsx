import React, {StrictMode, useState, useEffect, useRef, useCallback} from 'react'
import ReactDOM from 'react-dom/client';

export function size(object) {
	let n = 0
	for (let k in object) {
		n++
	}
	return n
}

function json(r) {
	console.log(r)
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

function Tickers({items, rref, ...rest}) {
	const list = new Array(items.length)

	for (let i = 0; i < items.length; i++) {
		list[i] = ((
			<option
				key={i}
				value={items[i]}
			>{items[i]}</option>
		))
	}

	return (
		<label htmlFor="search-input">
			<input ref={rref} {...rest} type="text" list="TODO"/>
			<datalist id="TODO">
				{list}
			</datalist>
		</label>
	)
}

const Dashboard = () => {
	const [ticker,     setTicker]      = useState("")
	const [tickers,    setTickers]     = useState([])
	const [calendar,   setCalendar]    = useState([])
	const [chain,      setChain]       = useState({})
	const [chains,     setChains]      = useState({})
	const [position,   setPosition]    = useState(true)
	const [type,       setType]        = useState(true)
	const [fetching,   setFetching]    = useState(false)
	const [strike,     setStrike]      = useState(0)
	const [expiration, setExpiration]  = useState(new Date(0))

	const input = useRef(null)

	const fmt = (date) => (date ? date.toISOString().slice(0, 10) : "")

	useEffect(() => {
		console.log(1)
		const request = new XMLHttpRequest();
		request.open("POST", "/tickers", true);

		let i = 0

		request.onreadystatechange = function(e) {
			switch (request.readyState) {
			case 3: break;
			default:
				return
			}

			const text = request.responseText.slice(i)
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

			setTickers(tickers => tickers.concat(lines))
		};

		request.send();
	}, [])

	useEffect(() => {
		console.log(2)
		if (chains === null || size(chains) > 0) {
			setChains({})
			//setExpiration(new Date())
		}

		if (ticker === "") {
			// no-op
		} else if (tickers.includes(ticker)) {
			input.current.setCustomValidity("")
			fetch(`/contracts/${type ? "call" : "put" }/${ticker}`)
				.then(json)
				.then((calendar) => {
					console.log("cal", calendar)
					const obj = {}
					for (let i = 0; calendar && i < calendar.length; i++){
						const date = new Date(Date.parse(calendar[i].expiration))
						if (fmt(date) in obj) {
							obj[fmt(date)][calendar[i].strike] = calendar[i]
						} else {
							obj[fmt(date)] = {}
							obj[fmt(date)][calendar[i].strike] = calendar[i]
						}
					}
					setChain(obj)
				})
				.catch((e) => console.log("error setting fetching", e))
		} else if (input.current) {
			input.current.setCustomValidity("ticker does not exist")
		} else {
			console.log("no handle on input")
		}
	}, [type, ticker])

	useEffect(() => {
		console.log(3)
		console.log("cal, type")
		if (chain === null || size(chain) <= 0) {
			console.log("chain", chain)
			return
		}

		let date = new Date();
		date.setDate(date.getDate() + 14);

		setFetching(true)
		fetch(`/chains/${type ? "call" : "put" }/${ticker}/${fmt(new Date())}/${fmt(date)}`)
			.then(json)
			.then((r) => (console.log("SETTING CHAINS:", r), setChains(r)))
			.catch((e) => console.log("ERROR fetching", e))
			.finally(() => setFetching(false))
	}, [type, ticker])

	let min = new Date();
	min.setFullYear(min.getFullYear() + 10);
	let max = new Date(0);

	for (let k in chains) {
		const d = new Date(k)
		if (d < min) {
			min = d
		}
		if (d > max) {
			max = d
		}
	}

	if (expiration.getTime() === 0) {
		let d = new Date(0), e = new Date(0)

		console.log("EXP 0")
		console.log("CHAIN", chain)
		for (let date in chain) {
			e = new Date(date)
			console.log("PRECHECK E", e)
			if (isNaN(e) || d.getTime() > e.getTime()) {
				continue
			}
			console.log("SETTING E", e)
			d = e
		}
		console.log("D", d, "D.GETSECONDS", d.getTime())
		if (d && d.getTime() > 0) {
			console.log("SETTING EXPIRATION", d)
			setExpiration(d)
		}
	}

	const rows = expiration ? new Array(size(chain[fmt(expiration)])) : []
	console.log("PUSH",  expiration, chain[fmt(expiration)])

	let i = 0
	for (let strike in chain[fmt(expiration)]) {
		console.log("UH", chains)
		rows[i++] = (
			<tr key={strike}>
				<td>
					<a href="#" onClick={(e) => { e.preventDefault(); setStrike(strike)}} >
						${(strike/100.).toFixed(2)}
					</a>
				</td>
				<td>
					<a href="#" onClick={(e) => { e.preventDefault(); setStrike(strike)}} >
						${(chain[fmt(expiration)][strike].o/100.).toFixed(2)}
					</a>
				</td>
				<td>
					<a href="#" onClick={(e) => { e.preventDefault(); setStrike(strike)}} >
						${(chain[fmt(expiration)][strike].c/100.).toFixed(2)}
					</a>
				</td>
				<td>
					<a href="#" onClick={(e) => { e.preventDefault(); setStrike(strike)}} >
						${(chain[fmt(expiration)][strike].h/100.).toFixed(2)}
					</a>
				</td>
				<td>
					<a href="#" onClick={(e) => { e.preventDefault(); setStrike(strike)}} >
						${(chain[fmt(expiration)][strike].l/100.).toFixed(2)}
					</a>
				</td>
				<td>
					<a href="#" onClick={(e) => { e.preventDefault(); setStrike(strike)}} >
						{chain[fmt(expiration)][strike].t}
					</a>
				</td>
				<td>
					<a href="#" onClick={(e) => { e.preventDefault(); setStrike(strike)}} >
						{chain[fmt(expiration)][strike].v}
					</a>
				</td>
				<td>
					<a href="#" onClick={(e) => { e.preventDefault(); setStrike(strike)}} >
						{chain[fmt(expiration)][strike].vw}
					</a>
				</td>
				<td>
					<a href="#" onClick={(e) => { e.preventDefault(); setStrike(strike)}} >
						{chain[fmt(expiration)][strike].otc ? "yes" : "no"}
					</a>
				</td>
			</tr>
		)
	}

	return (
		<React.Fragment>
			<div className="input-group" >
				<form onSubmit={e => e.preventDefault()} >
					<Tickers
						name="ticker"
						items={tickers}
						value={ticker}
						rref={input}
						className="form-control mb-3"
						onChange={(e) => {
							const v = e.target.value.toUpperCase().replace(/[^A-Z:]/g, '');
							setTicker(v)
						}}
					/>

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
						onChange={(e) => setDate(e.target.value)}
						min={fmt(min)}
						max={fmt(max)}
					/>
				</form>
			</div>

			{rows.length <= 0 ? null : (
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
			)}

			{strike === 0 ? null : (
				<em>{type ? "call" : "put"} {ticker} at ${(strike/100.).toFixed(2)} for {(chains[fmt(expiration)][strike].h/100.).toFixed(2)}</em>
			)}
		</React.Fragment>
	)
}

const root = ReactDOM.createRoot(document.getElementById('root'));
root.render(
	<StrictMode>
		<Dashboard />
	</StrictMode>
);
