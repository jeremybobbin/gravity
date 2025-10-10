import React, {StrictMode, useState, useEffect, useRef, useCallback, useReducer} from 'react'
import ReactDOM from 'react-dom/client'

function size(object) {
	let n = 0
	for (let k in object) {
		n++
	}
	return n
}

const Canvas = () => {
	const ref = useRef(null);
	const width = 0
	const height = 0

	const resize = useCallback((e) => {
		if (!ref.current) {
			return
		}
		ref.current.width  = e.target.innerWidth
		ref.current.height = e.target.innerHeight
	}, [])

	useEffect(() => {
		resize({ target: window })
		window.addEventListener('resize', resize);
		return window.removeEventListener.bind(null, 'resize', resize);
	}, [])

	return (
		<canvas
			onMouseMove={(e) => {
			}}
			ref={ref}
			width={width}
			height={height}
		>
		</canvas>
	)
}

const root = ReactDOM.createRoot(document.getElementById('root'))

root.render(
	<StrictMode>
		<Canvas />
	</StrictMode>
)
