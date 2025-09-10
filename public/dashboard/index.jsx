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
				key={items[i]}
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
	const [ticker, setTicker] = useState("")
	const [tickers, setTickers] = useState([])

	const [calendar, setCalendar] = useState([])

	const [direction, setDirection] = useState(null)
	const [type, setType] = useState(null)

	const input = useRef(null)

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
		if (ticker === "") {
			// no-op
		} else if (tickers.includes(ticker)) {
			input.current.setCustomValidity("")
			fetch(`/contracts/${ticker}`)
				.then(json)
				.then((r) => setCalendar(r))
				.catch((e) => console.log("error setting fetching calendar", e))
		} else if (input.current) {
			input.current.setCustomValidity("ticker does not exist")
		} else {
			console.log("no handle on input")
		}
	}, [ticker])

	const chains = {}

	for (let i = 0; calendar && i < calendar.length; i++){
		if (calendar[i].expiration in chains) {
			chains[calendar[i].expiration][calendar[i].strike] = calendar[i]
		} else {
			chains[calendar[i].expiration] = {}
			chains[calendar[i].expiration][calendar[i].strike] = calendar[i]
		}
	}

	let d
	for (k in chains) {
		d = k
		break
	}

	d = new Date(d)
	if (!isNaN(d)) {
		d = d.toISOString().slice(0, 10)
	}


	return (
		<div class="d-flex flex-row mt-2 w-100">
			<fieldset>
				<legend></legend>
				<label for="long">
					<input checked={direction === "long"} type="radio" id="long" name="direction" value="long" required/>
					Long
				</label>
				<label for="short">
					<input checked={direction === "short"} type="radio" id="short" name="direction" value="short" />
					Short
				</label>
			</fieldset>

			<fieldset>
				<legend></legend>
				<label for="call">
					<input checked={direction === "call"} type="radio" id="call" name="type" value="call" required/>
					Call
				</label>
				<label for="put">
					<input checked={direction === "put"} type="radio" id="put" name="type" value="put" />
					Put
				</label>
			</fieldset>

			<Tickers
				name="ticker"
				items={tickers}
				value={ticker}
				rref={input}
				onChange={(e) => {
					const v = e.target.value.toUpperCase().replace(/[^A-Z:]/g, '');
					if (v !== ticker) {
						setTicker(v)
					}
				}}
			/>

			<input
				type="date"
				id="start"
				name="trip-start"
				value={d}
				min={d}
				max={d}
			/>
		</div>
	)
}

const root = ReactDOM.createRoot(document.getElementById('root'));
root.render(
	<StrictMode>
		<Dashboard />
	</StrictMode>
);
