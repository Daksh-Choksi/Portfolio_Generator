import axios from "axios"
import { useEffect, useState } from "react"
import { useNavigate } from "react-router"

function UserChoice() {

  let [gitrepo, setGitrepo] = useState([])
  let gitusername = JSON.parse(localStorage.getItem("gitusername"))
  let [choice, setChoice] = useState([])
  let [repos, setRepos] = useState([{name: '', description: '', url: '', techstack: ''}])
  let mongo_id = JSON.parse(localStorage.getItem("Id"))
  let navigate = useNavigate()

  useEffect(() => {

  if (gitusername != '') {
    axios.post("http://localhost:4000/UserChoice", {gitusername: gitusername})
    .then((res) => {
      console.log(res.data)
      setGitrepo(res.data)
    })
    .catch(error => console.error(error))
  } 

  }, [])

  function Choices(e, repo) {
    let {checked, value} = e.target

    if (checked) {
      setChoice((prevChoice) => [...prevChoice, repo])
    }
    else {
      setChoice((prevChoice) => prevChoice.filter((label) => label.name != repo.name))
    }
  }

  function ActionRepoChoices(e) {
    e.preventDefault()
    console.log(choice)
    axios.post(`http://localhost:4000/SaveUserChoice?mongo_id=${mongo_id}`, choice)
    .then((res) => {
      console.log(res.data)
      localStorage.setItem("manual", "false")
      navigate('/FinalForm')
    })
    .catch(error => console.error(error))
  }

  function AddAnotherProject() {
    const newRepo = [...repos]
    newRepo.push({name: '', description: '', url: '', techstack: ''})
    setRepos(newRepo)
  }

  function ActionManualRepoChoices(e) {
    e.preventDefault()
    axios.post(`http://localhost:4000/SaveManualUserChoice?mongo_id=${mongo_id}`, repos)
    .then((res) => {
      console.log(res.data)
      localStorage.setItem("manual", "true")
      navigate('/FinalForm')
    })
    .catch(error => console.error(error))
  }

  function DeleteProject(idx) {
    const newRepo = [...repos]
    newRepo.splice(idx, 1)
    setRepos(newRepo)
  }

  return (
    <div>
      {
        (gitusername != '') ?
        <form onSubmit={ActionRepoChoices}>
          {gitrepo.map((repo, idx) => (
            <div key={idx}>
              <input className={{idx}} type="checkbox" onChange={(e) => Choices(e, repo)} value={repo.name}></input>
              <label className={{idx}}>{repo.name}</label>
            </div>
          ))}
          <button>Done</button>
        </form>
        :
        <form onSubmit={ActionManualRepoChoices}>
          {
            repos.map((repo, idx) => (
              <div key={idx}>
                <input type="text" placeholder="Project Name" onChange={(e) => {
                  const newRepo = [...repos]
                  newRepo[idx] = {...repo, name: e.target.value}
                  setRepos(newRepo)
                }} required value={repo.name || ''} style={{"display": "flex"}}></input>
                <input type="url" placeholder="URL (optional)" onChange={(e) => {
                  const newRepo = [...repos]
                  newRepo[idx] = {...repo, url: (e.target.value || '')}
                  setRepos(newRepo)
                }} value={repo.url || ''} style={{"display": "flex"}}></input>
                <textarea type="text" placeholder="Description" onChange={(e) => {
                  const newRepo = [...repos]
                  newRepo[idx] = {...repo, description: e.target.value}
                  setRepos(newRepo)
                }} required value={repo.description || ''}></textarea>
                <textarea placeholder="Tech Stack" onChange={(e) => {
                  const newRepo = [...repos]
                  newRepo[idx] = {...repo, techstack: (e.target.value || '')}
                  setRepos(newRepo)
                }} value={repo.techstack || ''} style={{"display": "flex"}}></textarea>
                <button onClick={() => DeleteProject(idx)}>Delete</button>
              </div>
            ))
          }
          <button onClick={AddAnotherProject}>Add Another Project</button>
          <button type="submit">Done</button>
        </form>
      }
    </div>
  )
}

export default UserChoice