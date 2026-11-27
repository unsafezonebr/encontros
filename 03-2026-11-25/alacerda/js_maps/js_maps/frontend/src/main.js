import { renderLogin } from './views/login.js'
import { renderDashboard } from './views/dashboard.js'

const root = document.getElementById('app')

function render() {
  if (localStorage.getItem('loggedIn')) {
    renderDashboard(root, render)
  } else {
    renderLogin(root, render)
  }
}

render()
