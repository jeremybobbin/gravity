import React, {StrictMode, useState, useEffect, useRef} from 'react'
import ReactDOM from 'react-dom/client';

const Dashboard = () => {

	return (
		<div class="d-flex flex-row mt-2 w-100">
			<div class="card text-bg-dark flex-fill overflow-x-auto me-2 ">
				<div class="card-header">
					Locations
				</div>
				<div class="card-body">
					Cock
				</div>
			</div>
			<div class="card text-bg-dark flex-fill overflow-x-auto">
				<div class="card-header">
					Cocky
				</div>
				<div class="card-body">
					Boy
				</div>
			</div>
		</div>
	)
}

const root = ReactDOM.createRoot(document.getElementById('root'));
root.render(
	<StrictMode>
		<Dashboard />
	</StrictMode>
);


