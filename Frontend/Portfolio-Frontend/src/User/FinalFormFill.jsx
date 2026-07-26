import axios from "axios"
import { useEffect, useRef, useState } from "react"
import { useNavigate } from "react-router"

function FinalFormFill() {
  let [fullName, setFullName] = useState('')
  let [shortBio, setShortBio] = useState('')
  let [tagline, setTagline] = useState('')
  let [image, setImage] = useState('')
  let [img, setimg] = useState('')
  let [longBio, setLongBio] = useState('')
  let [skills, setSkills] = useState('')
  let [education, setEducation] = useState([{institute: '', start: '', end: ''}])
  let [email, setEmail] = useState('')
  let [LinkedIn, setLinkedIn] = useState('')
  let [GitHub, setGitHub] = useState('')
  let [toggler, setToggler] = useState(false)
  let mongo_id = JSON.parse(localStorage.getItem('Id'))
  let manual = JSON.parse(localStorage.getItem('manual'))
  let navigate = useNavigate()
  let ref = useRef(false)

  console.log(img)

  async function GenerateInfo(name_of_the_endpoint, react_state) {
    const response = await fetch(`http://localhost:4000/PullAutomatedInfo${name_of_the_endpoint}?mongo_id=${mongo_id}&manual=${manual}`, {method: "POST"})
    const reader = response.body.getReader()
    const decoder = new TextDecoder()
    while(true) {
      let {done, value} = await reader.read()
      if (done) break

      const chunk = decoder.decode(value, {stream: true})
      react_state((prev) => prev += chunk)
    }
  }

  useEffect(() => {
    setFullName(JSON.parse(localStorage.getItem('fullName')))

    if (!toggler && !ref.current) {
      ref.current = true
      GenerateInfo("Bio", setLongBio)
      GenerateInfo("Tag", setTagline)
      GenerateInfo("ShortBio", setShortBio)
      GenerateInfo("Skills", setSkills)
    }
  }, [])

  function AddEducation() {
    setEducation((prevEd) => [...prevEd, {institute: '', start: '', end: ''}])
  }

  function DeleteEducation(idx) {
    let eds = [...education]
    eds.splice(idx, 1)
    setEducation(eds)
  }

  function SendFinalInformation(e) {
    e.preventDefault()

    axios.post(`http://localhost:4000/AddFinalInfo?mongo_id=${mongo_id}`, {fullName: fullName, shortBio: shortBio, tagline: tagline, longBio: longBio, skills: skills, education: education, email: email, LinkedIn: LinkedIn, GitHub: GitHub})
    .then((response) => {
      console.log(response.data)
    })
    .catch(error => console.error(error))

    let formdata = new FormData()
    formdata.append("profilePic", image)

    axios.post(`http://localhost:4000/upload?mongo_id=${mongo_id}`, formdata, {
      headers: {"Content-Type": "multipart/form-data"}
    })
    .then((response) => {
      console.log(response)
      setimg("http://localhost:4000" + response.data)
      navigate('/TemplateChoice')
    })
    .catch(error => console.error(error))

  }

  return (
    <div>
      <form onSubmit={SendFinalInformation}>
        <h2>Home Page/Intro</h2>
        <input type="text" placeholder="Full Name" onChange={(e) => setFullName(e.target.value || '')} value={fullName || ''}></input>
        <textarea placeholder="Short bio" onChange={(e) => setShortBio(e.target.value || '')} value={shortBio || ''}></textarea>
        <input type="text" placeholder="Short Tagline" onChange={(e) => setTagline(e.target.value || '')} value={tagline || 'Generating...'}></input>
        <input type="file" className="imageupload" accept=".jpg, .png, .jpeg" onChange={(e) => setImage(e.target.files[0])}></input>
        <label className="imageupload">Upload a Profile Image</label>
        {img && <img src={img} width="150"></img>}
        <h2>About Me Page</h2>
        <textarea placeholder="Longer bio/Background" onChange={(e) => setLongBio(e.target.value || '')} value={longBio || 'Generating....'} style={{"height": 400, "width": 800}}></textarea>
        <textarea placeholder="Skills" onChange={(e) => setSkills(e.target.value || '')} value={skills || ''}></textarea>
        {education.map((ed, idx) => (
          <div key={idx}>
            <input type="text" placeholder="Education Institution" onChange={(e) => {
              let new_education = [...education]
              new_education[idx] = {...ed, institute: (e.target.value || '')}
              setEducation(new_education)
            }} value={ed.institute || ''}></input>
            <input type="date" placeholder="Start Date" onChange={(e) => {
              let new_education = [...education]
              new_education[idx] = {...ed, start: (e.target.value || '')}
              setEducation(new_education)
            }} value={ed.start || ''}></input>
            <input type="date" placeholder="End Date" onChange={(e) => {
              let new_education = [...education]
              new_education[idx] = {...ed, end: (e.target.value || '')}
              setEducation(new_education)
            }} value={ed.end || ''}></input>
            <button onClick={() => DeleteEducation(idx)}>Delete</button>
          </div>
        ))}
        <button onClick={AddEducation}>Add</button>
        <h2>Contact Page</h2>
        <input type="email" placeholder="Professional Email" required onChange={(e) => setEmail((e.target.value || ''))} value={email || ''}></input>
        <input type="url" placeholder="Linkedin URL (optional)" onChange={(e) => setLinkedIn((e.target.value || ''))} value={LinkedIn || ''}></input>
        <input type="url" placeholder="GitHub URL (optional)" onChange={(e) => setGitHub((e.target.value || ''))} value={GitHub || ''}></input>
        <button>Submit</button>
      </form>
    </div>
  )
}

export default FinalFormFill