import axios from "axios"


function TemplateChoice() {

  let mongo_id = JSON.parse(localStorage.getItem('Id'))
  let manual = JSON.parse(localStorage.getItem('manual'))

  function DownloadFileofTemplate(e) {
    e.preventDefault()

    axios.post(`http://localhost:4000/GetUserData?mongo_id=${mongo_id}&manual=${manual}`,{}, {responseType: 'blob'})
    .then((response) => {
      console.log(response.data)
      const url = window.URL.createObjectURL(new Blob([response.data]))
      const link = document.createElement('a')
      link.href = url
      link.setAttribute('download', 'portfolio.zip')
      document.body.appendChild(link)
      link.click()
      link.remove()
    })
    .catch(error => console.error(error))
  }

  return (
    <div>
      <form onSubmit={DownloadFileofTemplate}>
        <input type="radio" className="TemplateChoice"></input>
        <label className="TemplateChoice">Template 1</label>
        <button>Submit</button>
      </form>
    </div>
  )
}

export default TemplateChoice