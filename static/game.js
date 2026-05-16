const EMOJI = {
  farmer: '🧑‍🌾 Farmer',
  wolf:   '🐺 Wolf',
  goat:   '🐐 Goat',
  cabbage:'🥬 Cabbage',
};

let currentState = null;

async function fetchState() {
  const res = await fetch('/api/state');
  currentState = await res.json();
  render(currentState);
}

async function makeMove(carry) {
  const res = await fetch('/api/move', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ carry }),
  });
  if (!res.ok) return; // invalid move
  currentState = await res.json();
  render(currentState);
}

async function resetGame() {
  const res = await fetch('/api/reset', { method: 'POST' });
  currentState = await res.json();
  render(currentState);
}

function render(state) {
  renderBanks(state);
  renderBoat(state);
  renderMessage(state);
  renderHistory(state);
  renderButtons(state);
}

function renderBanks(state) {
  const leftEl  = document.getElementById('left-entities');
  const rightEl = document.getElementById('right-entities');
  leftEl.innerHTML  = '';
  rightEl.innerHTML = '';

  const entities = ['farmer', 'wolf', 'goat', 'cabbage'];
  entities.forEach(name => {
    const side = state[name]; // "left" or "right"
    const div = document.createElement('div');
    div.className = 'entity' + (name === 'farmer' ? ' farmer' : '');
    div.textContent = EMOJI[name];
    (side === 'left' ? leftEl : rightEl).appendChild(div);
  });
}

function renderBoat(state) {
  const boatLeft  = document.getElementById('boat-left');
  const boatRight = document.getElementById('boat-right');
  if (state.farmer === 'left') {
    boatLeft.classList.remove('hidden');
    boatRight.classList.add('hidden');
  } else {
    boatRight.classList.remove('hidden');
    boatLeft.classList.add('hidden');
  }
}

function renderMessage(state) {
  const box = document.getElementById('message-box');
  box.textContent = state.message;
  box.className = 'message-box ' + (state.status === 'playing' ? '' : state.status);
}

function renderHistory(state) {
  const list = document.getElementById('history-list');
  list.innerHTML = '';
  (state.history || []).slice().reverse().forEach(entry => {
    const li = document.createElement('li');
    li.textContent = entry;
    list.appendChild(li);
  });
}

function renderButtons(state) {
  const playing = state.status === 'playing';
  document.querySelectorAll('.carry-btn').forEach(btn => {
    btn.disabled = !playing;
    if (playing) {
      const carry = btn.dataset.carry;
      // Disable item buttons if item is not on the farmer's side
      if (carry !== 'none') {
        const itemSide = state[carry];
        btn.disabled = itemSide !== state.farmer;
      }
    }
  });
}

// Event listeners
document.querySelectorAll('.carry-btn').forEach(btn => {
  btn.addEventListener('click', () => makeMove(btn.dataset.carry));
});

document.getElementById('reset-btn').addEventListener('click', resetGame);

// Initial load
fetchState();
