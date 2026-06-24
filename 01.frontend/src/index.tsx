import React from 'react';
import ReactDOM from 'react-dom/client';
import './css/index.css';
import { Basic } from './lib/Basic';
import "./config/App";
import reportWebVitals from './reportWebVitals';

const root = ReactDOM.createRoot(
  document.getElementById('root') as HTMLElement
);
root.render(<Basic />);

reportWebVitals();
