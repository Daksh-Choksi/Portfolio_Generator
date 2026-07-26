import axios from "axios"
import { useEffect, useRef } from "react"
import { useNavigate } from "react-router"

function CodeExchange() {
  let navigate = useNavigate()
  let calledRef = useRef(false)
  let state = import.meta.env.VITE_STATE
  useEffect(() => {
    let query_string = new URLSearchParams(window.location.search)
    console.log(query_string.get("code"))
    console.log(query_string.size)
    console.log(query_string.has("error"))
    console.log(query_string.get("state"), state)
    let code = query_string.get('code')
    // Now the link is working and we are getting the code and the state, so now we only need the send this code to the backend at the right time and get the access code and then save the user.
    if ((!query_string.has("error")) && query_string.get('state') === state && query_string.size !== 0 && query_string.has("code") && !calledRef.current && code) {
      calledRef.current = true
      axios.post("http://localhost:4000/AccessCodeExchange", {code: code})
      .then((res) => {
        console.log(res.data)
        navigate(`/GitSignup?sessionid=${res.data.sessionid}&login=${res.data.gitusername}`)
      })
      .catch(error => console.error(error))
    }
  }, [navigate, state])
  return (
    <>loading...</>
  )
}

export default CodeExchange