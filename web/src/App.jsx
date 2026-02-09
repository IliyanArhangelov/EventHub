import { BrowserRouter, Routes, Route, Link, useNavigate } from 'react-router-dom';
import Login from './Login';
import Register from './Register';
import EventList from './EventList';
import CreateEvent from './CreateEvent';
import MyBookings from './MyBookings';
import MyCreatedEvents from './MyCreatedEvents';
import EditEvent from './EditEvent';
import AdminPanel from './AdminPanel';
import EventDetails from './EventDetails';
import './App.css';

function Navigation() {
    const navigate = useNavigate();
    const token = localStorage.getItem('token');
    const role = localStorage.getItem('role');

    const handleLogout = () => {
        localStorage.removeItem('token');
        localStorage.removeItem('role');
        navigate('/login');
    };

    return (
        <nav style={{
            padding: '0 40px',
            background: '#222',
            color: 'white',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            position: 'fixed',
            top: 0,
            left: 0,
            right: 0,
            height: '70px',
            zIndex: 1000,
            boxShadow: '0 2px 10px rgba(0,0,0,0.3)',
            width: '100%'
        }}>
            <Link to="/events" style={{ color: 'white', textDecoration: 'none', fontWeight: 'bold', fontSize: '1.4em', letterSpacing: '1px' }}>
                EVENT HUB
            </Link>

            <div style={{ display: 'flex', alignItems: 'center', gap: '20px' }}>
                {!token ? (
                    <>
                        <Link to="/login" style={{ color: 'white', textDecoration: 'none' }}>Login</Link>
                        <Link to="/register" style={{ color: '#4caf50', fontWeight: 'bold', textDecoration: 'none' }}>Register</Link>
                    </>
                ) : (
                    <>
                        <Link to="/my-bookings" style={{ color: 'white', textDecoration: 'none' }}>🎫 My Bookings</Link>

                        {role === 'organizer' && (
                            <>
                                <Link to="/my-created-events" style={{ color: '#00bcd4', textDecoration: 'none', fontWeight: 'bold' }}>Dashboard</Link>
                                <Link to="/create" style={{ color: '#ffeb3b', textDecoration: 'none', fontWeight: 'bold' }}>+ Event</Link>
                            </>
                        )}

                        {role === 'admin' && (
                            <Link to="/admin" style={{ color: '#f44336', textDecoration: 'none', fontWeight: 'bold' }}>🛡️ Admin</Link>
                        )}

                        <button
                            onClick={handleLogout}
                            style={{
                                background: '#dc3545', color: 'white', border: 'none',
                                cursor: 'pointer', padding: '8px 16px', borderRadius: '6px', fontWeight: 'bold'
                            }}
                        >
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
            <div style={{ marginTop: '70px' }}>
                <Routes>
                    <Route path="/register" element={<Register />} />
                    <Route path="/login" element={<Login />} />
                    <Route path="/" element={<div className="main-content"><EventList /></div>} />
                    <Route path="/events" element={<div className="main-content"><EventList /></div>} />
                    <Route path="/events/:id" element={<div className="main-content"><EventDetails /></div>} />
                    <Route path="/my-bookings" element={<div className="main-content"><MyBookings /></div>} />
                    <Route path="/create" element={<div className="main-content"><CreateEvent /></div>} />
                    <Route path="/my-created-events" element={<div className="main-content"><MyCreatedEvents /></div>} />
                    <Route path="/edit" element={<div className="main-content"><EditEvent /></div>} />
                    <Route path="/admin" element={<div className="main-content"><AdminPanel /></div>} />
                </Routes>
            </div>
        </BrowserRouter>
    );
}

export default App;