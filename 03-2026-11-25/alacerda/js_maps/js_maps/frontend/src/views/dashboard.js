import { fetchData } from '../api.js'

export function renderDashboard(root, onLogout) {
  root.innerHTML = `
    <h1>Dashboard</h1>
    <button id="logout">Sair</button>
    <div id="widgets">carregando...</div>
  `

  root.querySelector('#logout').addEventListener('click', () => {
    localStorage.removeItem('loggedIn')
    onLogout()
  })

  fetchData().then(({ items }) => {
    root.querySelector('#widgets').innerHTML = items
      .map((item) => `<div class="widget">${item.label}</div>`)
      .join('')
  })
}
