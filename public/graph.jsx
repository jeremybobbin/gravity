import React, {StrictMode, useState, useEffect, useRef, useCallback} from 'react'
import ReactDOM from 'react-dom/client'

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


export default function Graph({price, strike, contract, width, height, position, fn}) {
	const [x, setX] = useState(0)
	const [y, setY] = useState(0)
	const canvas    = useRef(null)

	useEffect(() => {
		if (!canvas || !canvas.current || !price || !strike) {
			return
		}

		const ctx = canvas.current.getContext("2d");

		ctx.beginPath()
		ctx.rect((strike/(price*2))*width, 0, 2, width);
		const old = ctx.fillStyle
		ctx.fillStyle = 'blue';
		ctx.fill()
		ctx.fillStyle = 'black';
		ctx.closePath()

		return ctx.clearRect.bind(ctx, (strike/(price*2))*width-1, 0, 4, height)
	}, [strike, width, height])

	useEffect(() => {
		if (!canvas.current) {
			return
		}

		const f = grid(canvas.current, width, height)
		const g = numbers(canvas.current, price, width, height)
		return () => { f(); g() }
	}, [width, height, price, strike])

	useEffect(() => {
		if (!canvas || !canvas.current || !price) {
			return
		}

		return numbers(canvas.current, price, width, height)
	}, [price])

	useEffect(() => {
		if (!canvas.current) {
			return
		}

		const ctx = canvas.current.getContext("2d");

		ctx.beginPath()
		ctx.setLineDash([])

		for (let i = 0; i <= 12; i += 1) {
			const underlying = (i/12)*2*price
			const net = fn({ strike, contract, underlying })
			console.log("net", net)
			const n = (i/12)*width
			let m
			if (position) {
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
	}, [width, height, price, strike, position, fn])

	if (width === 0 || height === 0) {
		return null
	}

	return (
		<React.Fragment>
			<em> {x}, </em>
			<em> {y.toFixed(0)}% </em>
			<br />
			<canvas
				onMouseMove={(e) => {
					const q = ((e.offsetX/canvas.current.width)*price*2)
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
