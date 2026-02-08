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
            padding: '15px 20px',
            background: '#333',
            color: 'white',
            display: 'flex',
            alignItems: 'center',
            position: 'sticky',
            top: 0,
            zIndex: 1000,
            boxShadow: '0 2px 10px rgba(0,0,0,0.5)',
            width: '100%',
            boxSizing: 'border-box'
        }}>
            <Link to="/events" style={{ color: 'white', marginRight: 20, textDecoration: 'none', fontWeight: 'bold', fontSize: '1.2em' }}>
                EVENT HUB
            </Link>

            <div style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: '15px' }}>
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
                                <Link to="/my-created-events" style={{ color: '#00bcd4', textDecoration: 'none', fontWeight: 'bold' }}>
                                    📊 Dashboard
                                </Link>
                                <Link to="/create" style={{ color: '#ffeb3b', textDecoration: 'none', fontWeight: 'bold' }}>
                                    + Create Event
                                </Link>
                            </>
                        )}

                        {role === 'admin' && (
                            <Link to="/admin" style={{ color: '#f44336', textDecoration: 'none', fontWeight: 'bold' }}>
                                🛡️ Admin Panel
                            </Link>
                        )}

                        <button
                            onClick={handleLogout}
                            style={{
                                background: '#dc3545', color: 'white', border: 'none',
                                cursor: 'pointer', padding: '8px 12px', borderRadius: '5px', fontWeight: 'bold'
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
            {}
            <div style={{ padding: '20px' }}>
                <Routes>
                    <Route path="/register" element={<Register />} />
                    <Route path="/login" element={<Login />} />
                    <Route path="/" element={<EventList />} />
                    <Route path="/events" element={<EventList />} />
                    <Route path="/events/:id" element={<EventDetails />} />
                    <Route path="/my-bookings" element={<MyBookings />} />
                    <Route path="/create" element={<CreateEvent />} />
                    <Route path="/my-created-events" element={<MyCreatedEvents />} />
                    <Route path="/edit" element={<EditEvent />} />
                    <Route path="/admin" element={<AdminPanel />} />
                </Routes>
            </div>
        </BrowserRouter>
    );
}

export default App;