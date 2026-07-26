import { useState } from 'react'
import {Route, RouterProvider, createBrowserRouter, createRoutesFromElements} from "react-router-dom"
import Signup from './Auth/Signup'
import Home from './Home'
import Login from './Auth/Login'
import UserChoice from './User/UserChoice'
import GitHubSignup from './Auth/GitHubSignup'
import CodeExchange from './Auth/CodeExchange'
import FinalFormFill from './User/FinalFormFill'
import TemplateChoice from './TemplateChoice'

function App() {

  let router = createBrowserRouter (
    createRoutesFromElements (
      <Route path='/'>
        <Route path='/' element={<Home />} />
        <Route path='/Signup' element={<Signup/>}></Route>
        <Route path='/Login' element={<Login />} />
        <Route path='/UserChoice' element={<UserChoice />}/>
        <Route path='/GitSignup' element={<GitHubSignup />}></Route>
        <Route path='/CodeExchange' element={<CodeExchange />}/>
        <Route path='/FinalForm' element={<FinalFormFill />}/> 
        <Route path='/TemplateChoice' element={<TemplateChoice />}/>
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
