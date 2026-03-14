import { useState, useEffect } from 'react';
import { getUserId, setUserId, createGame, listGames, getGame } from './api';
import './index.css';

// Simple mock for empty App.css to prevent errors
// import './App.css'; // Removed, using index.css only

function Login({ onLogin }) {
  const [username, setUsername] = useState('');
  
  const handleSubmit = (e) => {
    e.preventDefault();
    if (username.trim()) {
      setUserId(username.trim());
      onLogin(username.trim());
    }
  };

  return (
    <div className="login-container glass-panel">
      <h1 className="login-title">Tic-Tac-Toe</h1>
      <p className="login-sub">Enter a username to start playing</p>
      
      <form className="login-form" onSubmit={handleSubmit}>
        <input 
          type="text" 
          className="input-base" 
          placeholder="Username (e.g., player1)" 
          value={username}
          onChange={(e) => setUsername(e.target.value)}
          autoFocus
          required
        />
        <button type="submit" className="btn">
          Join Game
        </button>
      </form>
    </div>
  );
}

function Dashboard({ userId, onLogout, onSelectGame }) {
  const [games, setGames] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const fetchGames = async () => {
    setLoading(true);
    try {
      const data = await listGames();
      // Handle the case where backend returns null instead of []
      setGames(data || []);
      setError(null);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchGames();
  }, []);

  const handleCreateGame = async () => {
    try {
      const game = await createGame();
      setGames([game, ...games]);
      onSelectGame(game.id);
    } catch (err) {
      alert('Failed to create game: ' + err.message);
    }
  };

  const getStatusClass = (status) => {
    if (status === 1) return 'status-active';
    if (status === 2) return 'status-finished';
    return 'status-waiting';
  };

  const getStatusText = (status) => {
    if (status === 1) return 'Active';
    if (status === 2) return 'Finished';
    return 'Waiting';
  };

  return (
    <div className="dashboard-container glass-panel">
      <div className="dashboard-header">
        <div>
          <h2>Welcome, <span style={{ color: 'var(--accent)' }}>{userId}</span></h2>
          <p style={{ color: 'var(--text-secondary)' }}>Your Game Lobby</p>
        </div>
        <div style={{ display: 'flex', gap: '1rem' }}>
          <button className="btn secondary" onClick={onLogout}>Logout</button>
          <button className="btn" onClick={handleCreateGame}>
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>
            New Game
          </button>
        </div>
      </div>

      {loading ? (
        <div className="loading">
          <svg className="spinner" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={{ animation: 'spin 1s linear infinite' }}><line x1="12" y1="2" x2="12" y2="6"></line><line x1="12" y1="18" x2="12" y2="22"></line><line x1="4.93" y1="4.93" x2="7.76" y2="7.76"></line><line x1="16.24" y1="16.24" x2="19.07" y2="19.07"></line><line x1="2" y1="12" x2="6" y2="12"></line><line x1="18" y1="12" x2="22" y2="12"></line><line x1="4.93" y1="19.07" x2="7.76" y2="16.24"></line><line x1="16.24" y1="7.76" x2="19.07" y2="4.93"></line></svg>
          Loading your games...
        </div>
      ) : error ? (
        <div className="empty-state" style={{ color: 'var(--danger)' }}>
          <p>Error loading games: {error}</p>
          <button className="btn" style={{ marginTop: '1rem' }} onClick={fetchGames}>Retry</button>
        </div>
      ) : games.length === 0 ? (
        <div className="empty-state">
          <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" style={{ marginBottom: '1rem', opacity: 0.5 }}><rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect><line x1="3" y1="9" x2="21" y2="9"></line><line x1="3" y1="15" x2="21" y2="15"></line><line x1="9" y1="3" x2="9" y2="21"></line><line x1="15" y1="3" x2="15" y2="21"></line></svg>
          <p>You haven't played any games yet.</p>
          <button className="btn" style={{ marginTop: '1rem' }} onClick={handleCreateGame}>Start your first game</button>
        </div>
      ) : (
        <div className="games-grid">
          {games.map(game => (
            <div key={game.id} className="game-card glass-panel" onClick={() => onSelectGame(game.id)}>
              <div className="game-card-header">
                <strong>Game #{game.id.substring(0, 6)}</strong>
                <span className={`game-status ${getStatusClass(game.status)}`}>
                  {getStatusText(game.status)}
                </span>
              </div>
              <div className="game-players">
                Created: {new Date(game.created_at).toLocaleDateString()}
              </div>
              <button className="btn secondary" style={{ width: '100%' }}>Play Locally</button>
            </div>
          ))}
        </div>
      )}
      <style>{`
        @keyframes spin { 100% { transform: rotate(360deg); } }
      `}</style>
    </div>
  );
}

function GameBoard({ gameId, onBack }) {
  const [board, setBoard] = useState(Array(9).fill(null));
  const [isXNext, setIsXNext] = useState(true);
  const [game, setGame] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const fetchGame = async () => {
      try {
        const data = await getGame(gameId);
        setGame(data);
      } catch (err) {
        console.error(err);
      } finally {
        setLoading(false);
      }
    };
    fetchGame();
  }, [gameId]);

  const winner = calculateWinner(board);
  const isDraw = !winner && board.every(cell => cell !== null);

  const handleClick = (index) => {
    if (board[index] || winner) return;

    const newBoard = [...board];
    newBoard[index] = isXNext ? 'X' : 'O';
    setBoard(newBoard);
    setIsXNext(!isXNext);
  };

  const getStatus = () => {
    if (winner) return `Winner: ${winner}`;
    if (isDraw) return "It's a Draw!";
    return `Next Player: ${isXNext ? 'X' : 'O'}`;
  };

  if (loading) return <div>Loading board...</div>;

  return (
    <div className="game-container glass-panel">
      <div className="game-header">
        <button className="btn secondary" onClick={onBack}>
          &larr; Back
        </button>
        <h2>Game #{gameId.substring(0, 6)}</h2>
        <div style={{ width: '80px' }}></div> {/* Spacer for centering */}
      </div>

      <div style={{ 
        fontSize: '1.25rem', 
        fontWeight: 'bold',
        marginBottom: '1rem',
        color: winner ? 'var(--success)' : (isDraw ? 'var(--text-secondary)' : 'var(--text-primary)')
      }}>
        {getStatus()}
      </div>

      <div className="board">
        {board.map((cell, idx) => (
          <div 
            key={idx} 
            className={`cell ${cell ? cell.toLowerCase() : ''} ${cell ? 'occupied' : ''}`}
            onClick={() => handleClick(idx)}
          >
            {cell}
          </div>
        ))}
      </div>

      <button 
        className="btn secondary" 
        onClick={() => {
          setBoard(Array(9).fill(null));
          setIsXNext(true);
        }}
        style={{ marginTop: '2rem', width: '100%' }}
      >
        Restart Local Match
      </button>
    </div>
  );
}

// Helper function
function calculateWinner(squares) {
  const lines = [
    [0, 1, 2], [3, 4, 5], [6, 7, 8], // rows
    [0, 3, 6], [1, 4, 7], [2, 5, 8], // cols
    [0, 4, 8], [2, 4, 6]             // diagonals
  ];
  for (let i = 0; i < lines.length; i++) {
    const [a, b, c] = lines[i];
    if (squares[a] && squares[a] === squares[b] && squares[a] === squares[c]) {
      return squares[a];
    }
  }
  return null;
}

export default function App() {
  const [userId, setUserIdState] = useState(getUserId());
  const [activeGameId, setActiveGameId] = useState(null);

  const handleLogin = (id) => setUserIdState(id);
  
  const handleLogout = () => {
    setUserId('');
    setUserIdState('');
    setActiveGameId(null);
  };

  return (
    <div className="container" style={{ display: 'flex', minHeight: '100vh', padding: '2rem 1rem' }}>
      <div className="app-wrapper">
        {!userId ? (
          <Login onLogin={handleLogin} />
        ) : activeGameId ? (
          <GameBoard gameId={activeGameId} onBack={() => setActiveGameId(null)} />
        ) : (
          <Dashboard userId={userId} onLogout={handleLogout} onSelectGame={setActiveGameId} />
        )}
      </div>
    </div>
  );
}
