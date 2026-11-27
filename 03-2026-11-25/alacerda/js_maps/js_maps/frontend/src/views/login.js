import { login } from '../api.js'

export function renderLogin(root, onSuccess) {
  root.innerHTML = `
    <h1>Entrar</h1>
    <form id="login-form">
      <input name="username" placeholder="usuário" value="demo" />
      <input name="password" type="password" placeholder="senha" value="demo123" />
      <button type="submit">Entrar</button>
      <p class="error" id="login-error"></p>
    </form>
  `

  root.querySelector('#login-form').addEventListener('submit', async (e) => {
    e.preventDefault()
    const form = new FormData(e.target)
    const result = await login(form.get('username'), form.get('password'))
    if (result.ok) {
      localStorage.setItem('loggedIn', '1')
      onSuccess()
    } else {
      root.querySelector('#login-error').textContent = result.error ?? 'erro ao entrar'
    }
  })
}
