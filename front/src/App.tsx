import { BrowserRouter, Route, Routes } from "react-router";
import Login from "./pages/login";
import SignUp from "./pages/sign-up";
import Home from "./pages/Home";
import FillDetails from "./pages/fill-details";
import Success from "./pages/success";

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/login" element={<Login />} />
        <Route path="/sign-up" element={<SignUp />} />
        <Route path="/fill-details" element={<FillDetails />} />
        <Route path="/success" element={<Success />} />
      </Routes>
    </BrowserRouter>
  );
}

export default App;