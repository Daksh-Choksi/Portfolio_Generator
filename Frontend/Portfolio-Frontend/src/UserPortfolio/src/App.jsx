import { useState } from 'react'
import {Route, RouterProvider, createBrowserRouter, createRoutesFromElements} from "react-router-dom"
import Home from './Home'
import AboutMe from './AboutMe'
import ProjectsPage from './ProjectsPage'
import ContactPage from './ContactPage'

function App() {

  let router = createBrowserRouter (
    createRoutesFromElements (
      <Route path='/'>
        <Route path='/' element={<Home />}></Route>
        <Route path='/AboutMe' element={<AboutMe />}></Route>
        <Route path='/ProjectsPage' element={<ProjectsPage />}></Route>
        <Route path='/ContactPage' element={<ContactPage />}></Route>
      </Route>
    )
  )

  return (
    <div>
      <RouterProvider router={router} />
    </div>
  )

}

export default App
