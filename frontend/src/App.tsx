import wailsLogo from './assets/wails.png'
import './App.css'
import AddSsh from "./forms/AddSsh.form";
import Terminal from "./Terminal";

function App() {
    return (
        <div className="min-h-screen bg-white grid grid-cols-1 place-items-center justify-items-center mx-auto py-8">
            <AddSsh/>
            <Terminal/>
        </div>
    )
}

export default App
