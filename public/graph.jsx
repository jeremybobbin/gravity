import React, {StrictMode, useState, useEffect, useRef, useCallback} from 'react'
import ReactDOM from 'react-dom/client'

function call({ strike, contract, underlying }) {
	const n = strike - underlying
	return Math.max(n, contract)
}

export default function Graph({quote, width, height}) {
	const [x, setX] = useState(0)
	const [y, setY] = useState(0)
	const canvas    = useRef(null)

	useEffect(() => {
		if (!canvas.current) {
			return
		}

		const {width, height} = canvas.current
		const ctx = canvas.current.getContext("2d");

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
			console.log("drawing", i)
		}

		ctx.closePath()

		ctx.moveTo(0, width/2)
		ctx.fillRect(0, width/2, width, 2);
		ctx.fillRect(1/2*width, 0, 2, width);

		ctx.stroke()
	}, [width, height])

	useEffect(() => {
		if (canvas === null || canvas.current === null || quote === 0) {
			return
		}

		const ctx = canvas.current.getContext("2d");

		const {width, height} = canvas.current

		for (let i = 1; i < 12; i += 1) {
			const n = (i/12)*width 
			const str = (((i/12)*quote*2)/1000).toFixed(2)
			const m = ctx.measureText(str)
			ctx.fillText(str, n+3, (width/2)+m.actualBoundingBoxAscent+3)
		}

		context.beginPath();

		return () => {
			for (let i = 1; i < 12; i += 1) {
				const n = (i/12)*width 
				ctx.clearRect(n+4, width/2+4, (1/12)*width-5, 1/12*width-5)
			}
		}

		ctx.stroke()
	}, [quote])

	if (width === 0 || height === 0) {
		return null
	}

	return (
		<React.Fragment>
			<em> {x}, </em>
			<em> {y} </em>
			<br />
			<canvas
				onMouseMove={(e) => {
					const q = ((e.offsetX/canvas.current.width)*quote*2)
					setX((q/1000).toFixed(2))
					setY(e.offsetY)
				}}
				ref={canvas}
				width={width}
				height={height}
			>
			</canvas>
		</React.Fragment>
	)

}
