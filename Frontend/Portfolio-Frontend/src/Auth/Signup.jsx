import { useEffect, useState } from "react"
import axios from "axios"
import { useNavigate } from "react-router"

function Signup() {

  let [username, setUsername] = useState('')
  let [password, setPassword] = useState('')
  let [gitUsername, setGitUsername] = useState('')
  let [fullName, setFullName] = useState('')
  let [usernameExistToggle, setUsernameExistToggle] = useState(false)
  let navigate = useNavigate()

  function sendUserData() {
    axios.post('http://localhost:4000/Signup', {Username: username, Password: password, GitUsername: gitUsername, fullName: fullName})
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

  function SignupAction(e) {
    e.preventDefault()
    sendUserData()
  }

  function gitoption(e) {
    let {checked, value} = e.target

    if (checked) {
      setGitUsername('')
    }
  }

  function githubAuth() {
    window.location.href = "http://localhost:4000/GitHubLogin"
  }

  // This is working, now I just need to figure out how to make the login better

  return (
    <div>
      <form onSubmit={SignupAction}>
        <input type="text" placeholder="Username" onChange={(e) => setUsername(e.target.value)} required></input>
        <input type="text" placeholder="Full Name" onChange={(e) => setFullName(e.target.value)} required></input>
        <input type="password" placeholder="Password" onChange={(e) => setPassword(e.target.value)} required></input>
        <input type="checkbox" className="gitoption" onChange={(e) => gitoption(e)}></input>
        <label className="gitoption">Don't have a Git account</label>
        <button type="submit">Submit</button>
      </form>
      <h4 style={{"display": "flex", "justifyContent": "center"}}>---------------------------OR---------------------------</h4>
      <button onClick={githubAuth}>Login to Github</button>
      {
        usernameExistToggle ? 
        <h4>This username or git account already exists, Please choose another one or Login</h4>
        :
        <h2></h2>
      }
    </div>
  )
}

export default Signup
