import React, {StrictMode, useState, useEffect, useRef, useCallback} from 'react'
import ReactDOM from 'react-dom/client'

export function call({ strike, contract, underlying }) {
	if (!contract) {
		contract = 0
	}
	const n = underlying - strike
	return Math.max(n, -contract)
}


export function put({ strike, contract, underlying }) {
	if (!contract) {
		contract = 0
	}
	const n = strike - underlying
	return Math.max(n, -contract)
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

	return ((width, height) => {
		const ctx = canvas.getContext("2d");
		ctx.beginPath()
		for (let i = 1; i < 12; i += 1) {
			const n = (i/12)*width
			ctx.clearRect(n+4, width/2+4, (1/12)*width-5, 1/12*width-5)
		}
		ctx.closePath()
	}).bind(null, width, height)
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


export function Graph({legs, chain, price, width, height, fn}) {
	const [x, setX] = useState(0)
	const [y, setY] = useState(0)
	const canvas    = useRef(null)

	let contract
	if (legs && legs[0] && chain && chain[legs[0].strike]) {
		contract = chain[legs[0].strike][legs[0].position ? 1 : 0].price
	}

	useEffect(() => {
		if (!canvas || !canvas.current || !legs || !legs[0] || !legs[0].strike) {
			return
		}

		const ctx = canvas.current.getContext("2d");

		ctx.beginPath()
		ctx.rect((legs[0].strike/(price*2))*width, 0, 2, width);
		const old = ctx.fillStyle
		ctx.fillStyle = 'blue';
		ctx.fill()
		ctx.fillStyle = 'black';
		ctx.closePath()

		return ctx.clearRect.bind(ctx, (legs[0].strike/(price*2))*width-1, 0, 4, height)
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
		if (!canvas || !canvas.current || !legs || !legs[0] || !price) {
			return
		}

		return numbers(canvas.current, price, width, height)
	}, [legs])

	useEffect(() => {
		if (!canvas.current || !legs || !legs[0] || !price || !legs[0].strike) {
			return
		}

		const ctx = canvas.current.getContext("2d");

		ctx.beginPath()
		ctx.setLineDash([])

		for (let i = 0; i <= 12; i += 1) {
			const underlying = (i/12)*2*price
			const { strike } = legs[0]
			console.log("scu",  strike, contract, underlying )
			const net = fn({ strike, contract, underlying })
			console.log("net", net)
			const n = (i/12)*width
			let m
			if (legs[0].position) {
				m = (height/2)-((net/(2*price))*height)
				ctx.lineTo(n, m)
			} else {
				m = (height/2)+((net/(2*price))*height)
				ctx.lineTo(n, m)
			}
		}
		ctx.strokeStyle = 'green';
		ctx.stroke()
		ctx.strokeStyle = 'black';
		ctx.closePath()

		const f = grid(canvas.current, width, height)
		const g = numbers(canvas.current, price, width, height)
		return () => { f(); g() }
	}, [width, height, legs, position, fn])

	if (width === 0 || height === 0 || !legs || !legs[0]) {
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
					console.log("setting x", e.offsetX, width, legs[0])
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
