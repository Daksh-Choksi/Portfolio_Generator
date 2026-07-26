import axios from "axios"
import data from './UserData.json'

function Home() {

  return (
    <div>
      <h1>{data.fullname}</h1>
      <h2>{data.tagline}</h2>
      <h3>{data.shortbio}</h3>
      <a href="/AboutMe">About Me</a>
      <a href="/ProjectsPage">Projects</a>
      <a href="/ContactPage">Contact Me</a>
    </div>
  )
}

export default Home