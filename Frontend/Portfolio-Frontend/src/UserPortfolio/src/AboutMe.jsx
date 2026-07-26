import data from './UserData.json'

function AboutMe() {

  let skills = data.skills.split(',')
  console.log(skills)

  return (
    <div>
      <h3>{data.longbio}</h3>
      {data.education.map((ed, idx) => (
        <div key={idx}>
          <h3>{ed.institute}</h3>
          <h5>{ed.start} - {ed.end}</h5>
        </div>
      ))}
    </div>
  )
}

export default AboutMe