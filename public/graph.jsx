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


export function Graph({legs, chain, price, width, height, selected, fn}) {
	const [x, setX] = useState(0)
	const [y, setY] = useState(0)
	const canvas    = useRef(null)

	let contract
	if (legs && legs[selected] && chain && chain[legs[selected].strike]) {
		contract = chain[legs[selected].strike][legs[selected].position ? 1 : 0].price
	}

	useEffect(() => {
		if (!canvas || !canvas.current || !legs || !legs[selected] || !legs[selected].strike) {
			return
		}

		const ctx = canvas.current.getContext("2d");

		ctx.beginPath()
		for (let i = 0; i < legs.length; i++) {
			ctx.rect((legs[i].strike/(price*2))*width, 0, 2, width);
		}
		const old = ctx.fillStyle
		ctx.fillStyle = 'blue';
		ctx.fill()
		ctx.fillStyle = 'black';
		ctx.closePath()

		return () => {
			for (let i = 0; i < legs.length; i++) {
				ctx.clearRect((legs[i].strike/(price*2))*width-1, 0, 4, height)
			}
		}
	}, [legs, selected, width, height])

	useEffect(() => {
		if (!canvas.current) {
			return
		}

		const f = grid(canvas.current, width, height)
		const g = numbers(canvas.current, price, width, height)
		return () => { f(); g() }
	}, [width, height, price, legs, selected])

	useEffect(() => {
		if (!canvas || !canvas.current || !legs || !legs[selected] || !price) {
			return
		}

		return numbers(canvas.current, price, width, height)
	}, [legs])

	// green shit
	useEffect(() => {
		if (!canvas.current || !legs || !legs[selected] || !price || !legs[selected].strike) {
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

			for (let j = 0; j < legs.length; j++) {

				const { strike } = legs[j]

				if (!strike) {
					continue
				}

				const net = fn({ strike, contract, underlying })
				if (legs[j].position) {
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
	}, [width, height, legs, position, fn, selected])

	if (width === 0 || height === 0 || !legs || !legs[selected]) {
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
