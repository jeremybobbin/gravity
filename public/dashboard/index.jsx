import React, {StrictMode, useState, useEffect, useRef, useCallback} from 'react'
import ReactDOM from 'react-dom/client';

export function size(object) {
	let n = 0
	for (let k in object) {
		n++
	}
	return n
}

function text(r) {
	console.log(r)
	const { statusText } = r
	switch (r.status) {
	case 200:
		return r.text()
	case 204:
		throw { ...r, text: statusText}
	default:
		return r.text()
			.then(text => { throw {...r, text: text ? text : statusText } })
	}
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

export function Get(url) {
	return 
}

function Tickers({name, value, onChange, choices}) {

	const list = new Array(size(choices))

	let i = 0
	for (let id in choices) {
		const { text, type } = choices[id]
		list[i] = (
			<option
				key={id}
				value={text}
			>{text}</option>
		)
		i++
	}


	return (
		<label htmlFor="search-input">
			<input onChange={onChange} name={name} value={value} type="text" list="choices"/>
			<datalist id="choices">
				{list}
			</datalist>
		</label>
	)
}

const Dashboard = () => {
	const [ticker, setTicker] = useState("")
	const [tickers, setTickers] = useState({})
	const [calendar, setCalendar] = useState([])

	useEffect(() => {
		if (!ticker) {
			return
		}

		if (ticker in tickers) {
			console.log("ticker in cohices")
			fetch(`/contracts/${ticker}`)
				.then(json)
				.then((r) => (console.log("setting calendar", r), setCalendar(r)))
				.catch((e) => console.log("error setting fetching calendar", e))
		} else {
			fetch(`/tickers/${ticker}`)
				.then(text)
				.then(text => text.split("\n").reduce((a, id) => { a[id] = { id, text: id }; return a }, {}))
				.then(setTickers)
				.catch((e) => console.log("error setting tickers", e))
		}
	}, [ticker])

	const chains = {}

	if (calendar && calendar.length > 0) {
		for (let i = 0; i < calendar.length; i++){
			if (calendar[i].expiration in chains) {
				chains[calendar[i].expiration][calendar[i].strike] = calendar[i]
			} else {
				chains[calendar[i].expiration] = {}
				chains[calendar[i].expiration][calendar[i].strike] = calendar[i]
			}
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
			<Tickers
				name="ticker"
				tickers={tickers}
				value={ticker}
				onChange={(e) => { const v = e.target.value.toUpperCase().replace(/[^A-Z:]/g, ''); console.log("changed to", v); if (v !== ticker) { setTicker(v) } }}
			/>

			<fieldset>
				<legend></legend>
				<input type="radio" id="call" name="type" value="call" required/>
				<label for="call">Call</label>
				<input type="radio" id="put" name="type" value="put" />
				<label for="put">Put</label>
			</fieldset>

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
