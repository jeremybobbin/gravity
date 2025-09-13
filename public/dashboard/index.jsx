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

const Dashboard = () => {
	const [ticker,      setTicker]      = useState("")
	const [tickers,     setTickers]     = useState([])
	const [calendar,    setCalendar]    = useState([])
	const [expirations, setExpirations] = useState({})
	const [chain,       setChain]       = useState({})
	const [position,    setPosition]    = useState(true)
	const [type,        setType]        = useState(true)
	const [fetching,    setFetching]    = useState(false)
	const [strike,      setStrike]      = useState(0)
	const [expiration,  setExpiration]  = useState(new Date(0))

	const input = useRef(null)

	const fmt = (date) => (date ? date.toISOString().slice(0, 10) : "")

	useEffect(() => {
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
		if (chain === null || size(chain) > 0) {
			setChain({})
			//setExpiration(new Date())
		}

		if (ticker === "") {
			// no-op
		} else if (tickers.includes(ticker)) {
			input.current.setCustomValidity("")
			fetch(`/expirations/${type ? "call" : "put" }/${ticker}`)
				.then(json)
				.then(setExpirations)
				.catch((e) => console.log("error fetching expirations", e))
		} else if (input.current) {
			input.current.setCustomValidity("ticker does not exist")
		} else {
			console.log("no handle on input")
		}
	}, [type, ticker])

	useEffect(() => {
		if (expirations === null || size(expirations) <= 0) {
			return
		}

		let date = new Date();
		date.setDate(date.getDate() + 14);

		setFetching(true)
		fetch(`/chains/${type ? "call" : "put" }/${ticker}/${fmt(expiration)}`)
			.then(json)
			.then(setChain)
			.catch((e) => console.log("error fetching chains:", e))
			.finally(() => setFetching(false))
	}, [type, expiration])

	let min = new Date();
	min.setFullYear(min.getFullYear() + 10);
	let max = new Date(0);

	for (let k in expirations) {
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

		for (let date in expirations) {
			e = new Date(date)
			if (isNaN(e) || d.getTime() > e.getTime()) {
				continue
			}
			d = e
		}

		if (d && d.getTime() > 0) {
			setExpiration(d)
		}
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

			<Table chain={chain} expiration={expiration} setStrike={setStrike} />

			{strike === 0  || !(strike in chain) ? null : (
				<em>{type ? "call" : "put"} {ticker} at ${(strike/100.).toFixed(2)} for {(chain[strike].h/100.).toFixed(2)}</em>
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
