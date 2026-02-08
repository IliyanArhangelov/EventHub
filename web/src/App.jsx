import { BrowserRouter, Routes, Route, Link, useNavigate } from 'react-router-dom';
import Login from './Login';
import Register from './Register';
import EventList from './EventList';
import CreateEvent from './CreateEvent'; // <--- Увери се, че името тук съвпада с името на файла!

function Navigation() {
    const navigate = useNavigate();
    const token = localStorage.getItem('token');

    const handleLogout = () => {
        localStorage.removeItem('token');
        navigate('/login');
    };

    return (
        <nav style={{ padding: 20, background: '#333', color: 'white', marginBottom: 20, display: 'flex', alignItems: 'center' }}>
            <Link to="/events" style={{ color: 'white', marginRight: 20, textDecoration: 'none', fontWeight: 'bold' }}>EVENT HUB</Link>

            <div style={{ marginLeft: 'auto' }}>
                {!token ? (
                    <>
                        <Link to="/login" style={{ color: 'white', marginRight: 20 }}>Login</Link>
                        <Link to="/register" style={{ color: '#4caf50' }}>Register</Link>
                    </>
                ) : (
                    <>
                        {/* ЛИНКЪТ, КОЙТО ТИ ПРАВИ ПРОБЛЕМ */}
                        <Link to="/create" style={{ color: 'yellow', marginRight: 20, fontWeight: 'bold' }}>+ Create Event</Link>

                        <button onClick={handleLogout} style={{ background: 'red', color: 'white', border: 'none', cursor: 'pointer', padding: '5px 10px' }}>
                            Logout
                        </button>
                    </>
                )}
            </div>
        </nav>
    );
}

function App() {
    return (
        <BrowserRouter>
            <Navigation />
            <Routes>
                <Route path="/register" element={<Register />} />
                <Route path="/login" element={<Login />} />

                {/* ТУК Е ВАЖНОТО: Пътят трябва да съществува */}
                <Route path="/create" element={<CreateEvent />} />

                <Route path="/events" element={<EventList />} />
                <Route path="/" element={<EventList />} />
            </Routes>
        </BrowserRouter>
    );
}

export default App;