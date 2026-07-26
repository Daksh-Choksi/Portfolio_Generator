import data from './UserData.json'

function ProjectsPage() {

  return (
    <div>
      {data.repos.map((repo, idx) => (
        <div key={idx}>
          <h1>{repo.rep_name}</h1>
          {Object.keys(repo.techstack).map((stack, idx) => (
            <h1 key={idx}>{stack}</h1>
          ))}
          <h3>{repo.description}</h3>
          <h3><a href={repo.html_url}>Link to Project</a></h3>
        </div>
      ))}
    </div>
  )
}

export default ProjectsPage