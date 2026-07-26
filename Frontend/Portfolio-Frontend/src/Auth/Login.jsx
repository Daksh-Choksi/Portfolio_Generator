import axios from "axios"
import { useState } from "react"

function Login() {
  let [username, setUsername] = useState('')
  let [password, setPassword] = useState('')
  let [correctToggle, setCorrectToggle] = useState(false)
  
  function LoginAction(e) {
    e.preventDefault()
    axios.post("http://localhost:4000/Login", {username: username, password: password})
    .then((response) => {
      console.log(response.data)
      setCorrectToggle(false)
    })
    .catch(err => {
      if (err.response.data == "Wrong\n") {
        setCorrectToggle(true)
      }
      console.error(err)
    })
  }

  return (
    <div>
      <form onSubmit={LoginAction}>
        <input type="text" placeholder="Username" onChange={(e) => setUsername(e.target.value)}></input>
        <input type="password" placeholder="Password" onChange={(e) => setPassword(e.target.value)}></input>
        <button>Login</button>
      </form>
      {
        correctToggle ?
        <h4>Either the username or the password is wrong</h4>
        :
        <></>
      }
    </div>
  )
}

export default Login