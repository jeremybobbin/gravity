
class Item {
	constructor(canvas, x = 0, y = 0, mass = 1) {
		this.xy  = [x, y]
		this.dxy = [0,  0];
		this.mass = mass
		this.canvas = canvas
	}

	pull(item) {
		const d = [
			this.xy[0] - item.xy[0],
			this.xy[1] - item.xy[1],
		]

		const distance = Math.sqrt(Math.pow(d[0], 2) + Math.pow(d[1], 2))
		if (distance == 0) {
			return distance
		}
		this.dxy[0] -= Math.pow(item.mass, 2) * (d[0] / Math.pow(distance, 2))
		this.dxy[1] -= Math.pow(item.mass, 2) * (d[1] / Math.pow(distance, 2))

		return distance
	}


	tick(ctx) {
		let old = this.xy
		for (let i = 0; i < 2; i++) {
			this.xy[i] += this.dxy[i]

			if (i == 0) {
				if (this.xy[i] < 0) {
					this.xy[i] = 0.01
				}
				if (this.xy[i] > (this.canvas.width - this.mass))  {
					this.xy[i] = this.canvas.width-this.mass
				}
			} else {
				if (this.xy[i] < this.height) {
					this.xy[i] = this.height
				}
				if (this.xy[i] > (this.canvas.height))  {
					this.xy[i] = this.canvas.height
				}
			}

		}

	        ctx.beginPath();
	        ctx.arc(this.xy[0], this.canvas.height-this.xy[1], this.mass, 0, 2 * Math.PI);
	        ctx.fill()
	}
}

const canvas = document.getElementById('canvas')
const ctx = canvas.getContext("2d");

function resize(canvas, event) {
	canvas.width  = event.target.innerWidth  - 10
	canvas.height = event.target.innerHeight - 10
}

resize(canvas, { target: window })

let items = [
	new Item(canvas, 550, 500),
]

window.addEventListener('resize', resize.bind(null, canvas))
canvas.addEventListener('mousedown', ({x, y}) => {
	const item = new Item(canvas, x, canvas.height-y, 1)
	items.push(item)
})

function run(ctx) {
	document.title = items.length

	let i, j

	for (i = 0; i < items.length; i++) {
		for (j = 0; j < items.length; j++) {
			if (i === j) {
				continue
			}
			const distance = items[i].pull(items[j])
			if (distance <= items[j].mass/2  || distance <= items[i].mass/2) {
				items[i].mass = parseInt(items[i].mass) + parseInt(items[j].mass)
				items[i].dxy[0] += items[j].dxy[0]
				items[i].dxy[1] += items[j].dxy[1]

				items = [
					...items.slice(0, j),
					...items.slice(j+1),
				]
			}
		}
	}

	ctx.clearRect(0, 0, canvas.width, canvas.height);
	for (let i = 0; i < items.length; i++) {
		items[i].tick(ctx)
	}
	setTimeout(run, 20, ctx);
}

run(ctx)
