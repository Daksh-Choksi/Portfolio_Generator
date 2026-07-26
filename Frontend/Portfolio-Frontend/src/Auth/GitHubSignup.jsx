import axios from "axios"
import { useEffect, useState } from "react"
import { useNavigate, useSearchParams } from "react-router"

function GitHubSignup() {

  let [username, setUsername] = useState('')
  let [password, setPassword] = useState('')
  let [fullname, setFullname] = useState('')
  let [searchparams] = useSearchParams()
  let login = searchparams.get('login')
  let sessionid = searchparams.get('sessionid') 
  let navigate = useNavigate()
  let [usernameExistToggle, setUsernameExistToggle] = useState(false)

  console.log(sessionid, login)

  function sendUserData(e) {
    e.preventDefault()

    axios.post('http://localhost:4000/GitSignup', {username: username, fullname: fullname, password: password, gitusername: login, sessionid: sessionid})
    .then((response) => {
      console.log(response.data)
      setUsernameExistToggle(false)
      localStorage.setItem("Id", JSON.stringify(response.data.mongodb_id))
      localStorage.setItem("username", JSON.stringify(response.data.username))
      localStorage.setItem("gitusername", JSON.stringify(response.data.gitusername))
      localStorage.setItem("fullName", JSON.stringify(response.data.fullname))
      navigate('/UserChoice')
    })
    .catch(err => {
      if (err.response.data == "Username already exists\n") {
        setUsernameExistToggle(true)
      }
      console.error(err)
    })
  }

  return (
    <div>
      <form onSubmit={sendUserData}>
        <input type="text" placeholder="Username" onChange={(e) => setUsername(e.target.value)}></input>
        <input type="password" placeholder="Password" onChange={(e) => setPassword(e.target.value)}></input>
        <input type="text" placeholder="Full Name" onChange={(e) => setFullname(e.target.value)}></input>
        <button type="submit">Done</button>
      </form>
      {
        usernameExistToggle ?
        <h4>This username or Git account already exists, please choose another one or login</h4>
        :
        <h4></h4>
      }
    </div>
  )
}
// Now I have ollama setup, all I do have to do is make alteast two templates for the portfolio and decide what all information I want to automate in that and what all is to be put manually, thats all then it is done.
export default GitHubSignup