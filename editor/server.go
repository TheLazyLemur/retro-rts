package editor

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/yohamta/donburi"

	"retro/components"
	"retro/fixed"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type EntityDto struct {
	Id       int      `json:"id"`
	Position *Vec2Dto `json:"position,omitempty"`
	Velocity *Vec2Dto `json:"velocity,omitempty"`
}

type Vec2Dto struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

type StateMessage struct {
	Type     string      `json:"type"`
	Entities []EntityDto `json:"entities,omitempty"`
	Paused   bool        `json:"paused"`
}

type CommandMessage struct {
	Type     string  `json:"type"`
	EntityId int     `json:"entityId,omitempty"`
	Field    string  `json:"field,omitempty"`
	X        float32 `json:"x,omitempty"`
	Y        float32 `json:"y,omitempty"`
}

type Server struct {
	world         donburi.World
	drawableQuery *donburi.Query
	clients       map[*websocket.Conn]bool
	mu            sync.RWMutex
	broadcast     chan []byte
	Paused        bool
}

func NewServer(world donburi.World, drawableQuery *donburi.Query) *Server {
	return &Server{
		world:         world,
		drawableQuery: drawableQuery,
		clients:       make(map[*websocket.Conn]bool),
		broadcast:     make(chan []byte, 16),
	}
}

func (s *Server) UpdateWorld(world donburi.World, drawableQuery *donburi.Query) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.world = world
	s.drawableQuery = drawableQuery
}

func (s *Server) Start() {
	http.HandleFunc("/ws", s.handleWs)
	http.HandleFunc("/", s.handleIndex)

	go s.broadcastLoop()

	go func() {
		log.Println("Editor server running at http://localhost:8089")
		if err := http.ListenAndServe(":8089", nil); err != nil {
			log.Printf("Editor server error: %v", err)
		}
	}()
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(editorHtml))
}

func (s *Server) handleWs(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	s.mu.Lock()
	s.clients[conn] = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.clients, conn)
		s.mu.Unlock()
	}()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		s.handleCommand(msg)
	}
}

func (s *Server) handleCommand(msg []byte) {
	var cmd CommandMessage
	if err := json.Unmarshal(msg, &cmd); err != nil {
		return
	}

	switch cmd.Type {
	case "togglePause":
		s.Paused = !s.Paused
	case "setPosition":
		s.drawableQuery.Each(s.world, func(entry *donburi.Entry) {
			if int(entry.Entity().Id()) == cmd.EntityId {
				pos := components.Position.Get(entry)
				pos.X = fixed.FromFloat(cmd.X)
				pos.Y = fixed.FromFloat(cmd.Y)
			}
		})
	case "setVelocity":
		s.drawableQuery.Each(s.world, func(entry *donburi.Entry) {
			if int(entry.Entity().Id()) == cmd.EntityId {
				if entry.HasComponent(components.Velocity) {
					vel := components.Velocity.Get(entry)
					vel.X = fixed.FromFloat(cmd.X)
					vel.Y = fixed.FromFloat(cmd.Y)
				}
			}
		})
	}
}

func (s *Server) broadcastLoop() {
	for msg := range s.broadcast {
		s.mu.RLock()
		for conn := range s.clients {
			conn.WriteMessage(websocket.TextMessage, msg)
		}
		s.mu.RUnlock()
	}
}

func (s *Server) BroadcastState() {
	entities := []EntityDto{}

	s.drawableQuery.Each(s.world, func(entry *donburi.Entry) {
		dto := EntityDto{
			Id: int(entry.Entity().Id()),
		}

		if entry.HasComponent(components.Position) {
			pos := components.Position.Get(entry)
			dto.Position = &Vec2Dto{X: pos.X.ToFloat(), Y: pos.Y.ToFloat()}
		}

		if entry.HasComponent(components.Velocity) {
			vel := components.Velocity.Get(entry)
			dto.Velocity = &Vec2Dto{X: vel.X.ToFloat(), Y: vel.Y.ToFloat()}
		}

		entities = append(entities, dto)
	})

	msg := StateMessage{
		Type:     "state",
		Entities: entities,
		Paused:   s.Paused,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	select {
	case s.broadcast <- data:
	default:
	}
}

const editorHtml = `<!DOCTYPE html>
<html>
<head>
  <title>Retro Editor</title>
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, monospace;
      background: #1e1e2e;
      color: #cdd6f4;
      display: flex;
      height: 100vh;
    }
    .panel {
      padding: 16px;
      border-right: 1px solid #313244;
    }
    .hierarchy {
      width: 250px;
      overflow-y: auto;
    }
    .inspector {
      width: 300px;
      border-right: none;
    }
    h2 {
      font-size: 14px;
      color: #89b4fa;
      margin-bottom: 12px;
      text-transform: uppercase;
      letter-spacing: 1px;
    }
    .entity {
      padding: 8px 12px;
      margin-bottom: 4px;
      background: #313244;
      border-radius: 4px;
      cursor: pointer;
      transition: background 0.15s;
    }
    .entity:hover { background: #45475a; }
    .entity.selected { background: #89b4fa; color: #1e1e2e; }
    .entity-id { font-weight: 600; }
    .entity-pos { font-size: 12px; opacity: 0.7; margin-top: 2px; }
    .component {
      background: #313244;
      border-radius: 4px;
      padding: 12px;
      margin-bottom: 12px;
    }
    .component-title {
      font-size: 12px;
      color: #a6adc8;
      margin-bottom: 8px;
    }
    .field {
      display: flex;
      align-items: center;
      margin-bottom: 6px;
    }
    .field label {
      width: 24px;
      font-size: 12px;
      color: #a6adc8;
    }
    .field input {
      flex: 1;
      background: #1e1e2e;
      border: 1px solid #45475a;
      border-radius: 4px;
      padding: 6px 8px;
      color: #cdd6f4;
      font-size: 13px;
    }
    .field input:focus {
      outline: none;
      border-color: #89b4fa;
    }
    .status {
      position: fixed;
      bottom: 16px;
      left: 16px;
      font-size: 12px;
      color: #a6adc8;
    }
    .status.connected { color: #a6e3a1; }
    .status.disconnected { color: #f38ba8; }
    .toolbar {
      position: fixed;
      top: 0;
      left: 0;
      right: 0;
      height: 48px;
      background: #181825;
      border-bottom: 1px solid #313244;
      display: flex;
      align-items: center;
      padding: 0 16px;
      gap: 8px;
      z-index: 100;
    }
    .toolbar-btn {
      background: #313244;
      border: none;
      border-radius: 4px;
      padding: 8px 16px;
      color: #cdd6f4;
      font-size: 13px;
      cursor: pointer;
      display: flex;
      align-items: center;
      gap: 6px;
      transition: background 0.15s;
    }
    .toolbar-btn:hover { background: #45475a; }
    .toolbar-btn.active { background: #f38ba8; color: #1e1e2e; }
    .toolbar-btn svg { width: 16px; height: 16px; }
    .panels { display: flex; height: 100vh; padding-top: 48px; }
  </style>
</head>
<body>
  <div class="toolbar">
    <button id="pauseBtn" class="toolbar-btn" onclick="togglePause()">
      <svg id="pauseIcon" viewBox="0 0 24 24" fill="currentColor"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg>
      <svg id="playIcon" viewBox="0 0 24 24" fill="currentColor" style="display:none"><polygon points="5,3 19,12 5,21"/></svg>
      <span id="pauseLabel">Pause</span>
    </button>
  </div>
  <div class="panels">
  <div class="panel hierarchy">
    <h2>Hierarchy</h2>
    <div id="entities"></div>
  </div>
  <div class="panel inspector">
    <h2>Inspector</h2>
    <div id="inspector">
      <p style="color: #a6adc8; font-size: 13px;">Select an entity</p>
    </div>
  </div>
  </div>
  <div id="status" class="status disconnected">Disconnected</div>

  <script>
    let ws;
    let entities = [];
    let selectedId = null;
    let paused = false;
    let initialized = false;

    function connect() {
      ws = new WebSocket('ws://localhost:8089/ws');

      ws.onopen = () => {
        document.getElementById('status').textContent = 'Connected';
        document.getElementById('status').className = 'status connected';
        initialized = false;
      };

      ws.onclose = () => {
        document.getElementById('status').textContent = 'Disconnected';
        document.getElementById('status').className = 'status disconnected';
        setTimeout(connect, 1000);
      };

      ws.onmessage = (e) => {
        const msg = JSON.parse(e.data);
        if (msg.type === 'state') {
          entities = msg.entities;
          if (paused !== msg.paused) {
            paused = msg.paused;
            updatePauseButton();
          }
          if (!initialized) {
            initialized = true;
            renderHierarchy();
          }
          updateValues();
        }
      };
    }

    function updateValues() {
      entities.forEach(e => {
        const posX = document.getElementById('pos-x-' + e.id);
        const posY = document.getElementById('pos-y-' + e.id);
        const velX = document.getElementById('vel-x-' + e.id);
        const velY = document.getElementById('vel-y-' + e.id);
        const hierPos = document.getElementById('hier-pos-' + e.id);

        if (posX && document.activeElement !== posX) posX.value = e.position.x.toFixed(1);
        if (posY && document.activeElement !== posY) posY.value = e.position.y.toFixed(1);
        if (velX && document.activeElement !== velX) velX.value = e.velocity.x.toFixed(1);
        if (velY && document.activeElement !== velY) velY.value = e.velocity.y.toFixed(1);
        if (hierPos) hierPos.textContent = '(' + e.position.x.toFixed(1) + ', ' + e.position.y.toFixed(1) + ')';
      });
    }

    function togglePause() {
      ws.send(JSON.stringify({ type: 'togglePause' }));
    }

    function updatePauseButton() {
      const btn = document.getElementById('pauseBtn');
      const pauseIcon = document.getElementById('pauseIcon');
      const playIcon = document.getElementById('playIcon');
      const label = document.getElementById('pauseLabel');

      if (paused) {
        btn.classList.add('active');
        pauseIcon.style.display = 'none';
        playIcon.style.display = 'block';
        label.textContent = 'Resume';
      } else {
        btn.classList.remove('active');
        pauseIcon.style.display = 'block';
        playIcon.style.display = 'none';
        label.textContent = 'Pause';
      }
    }

    function renderHierarchy() {
      const container = document.getElementById('entities');
      container.innerHTML = entities.map(e => {
        const pos = e.position ? e.position.x.toFixed(1) + ', ' + e.position.y.toFixed(1) : '-';
        const selected = e.id === selectedId ? 'selected' : '';
        return '<div class="entity ' + selected + '" data-id="' + e.id + '">' +
          '<div class="entity-id">Entity ' + e.id + '</div>' +
          '<div class="entity-pos" id="hier-pos-' + e.id + '">(' + pos + ')</div>' +
        '</div>';
      }).join('');

      container.querySelectorAll('.entity').forEach(el => {
        el.onclick = () => selectEntity(parseInt(el.dataset.id));
      });
    }

    function selectEntity(id) {
      selectedId = id;
      renderHierarchy();
      renderInspector();
    }

    function renderInspector() {
      const container = document.getElementById('inspector');

      if (selectedId === null) {
        container.innerHTML = '<p style="color: #a6adc8; font-size: 13px;">Select an entity</p>';
        return;
      }

      const entity = entities.find(e => e.id === selectedId);
      if (!entity) {
        container.innerHTML = '<p style="color: #a6adc8; font-size: 13px;">Entity not found (id: ' + selectedId + ')</p>';
        return;
      }

      let html = '<div style="margin-bottom: 12px; color: #89b4fa; font-weight: 600;">Entity ' + entity.id + '</div>';

      if (entity.position) {
        html += '<div class="component">' +
          '<div class="component-title">Position</div>' +
          '<div class="field"><label>X</label><input type="number" step="0.1" id="pos-x-' + entity.id + '" value="' + entity.position.x.toFixed(1) + '" onchange="setPosition(' + entity.id + ', this.value, null)"></div>' +
          '<div class="field"><label>Y</label><input type="number" step="0.1" id="pos-y-' + entity.id + '" value="' + entity.position.y.toFixed(1) + '" onchange="setPosition(' + entity.id + ', null, this.value)"></div>' +
        '</div>';
      }

      if (entity.velocity) {
        html += '<div class="component">' +
          '<div class="component-title">Velocity</div>' +
          '<div class="field"><label>X</label><input type="number" step="0.1" id="vel-x-' + entity.id + '" value="' + entity.velocity.x.toFixed(1) + '" onchange="setVelocity(' + entity.id + ', this.value, null)"></div>' +
          '<div class="field"><label>Y</label><input type="number" step="0.1" id="vel-y-' + entity.id + '" value="' + entity.velocity.y.toFixed(1) + '" onchange="setVelocity(' + entity.id + ', null, this.value)"></div>' +
        '</div>';
      }

      container.innerHTML = html;
    }

    function setPosition(id, x, y) {
      const entity = entities.find(e => e.id === id);
      if (!entity || !entity.position) return;

      ws.send(JSON.stringify({
        type: 'setPosition',
        entityId: id,
        x: x !== null ? parseFloat(x) : entity.position.x,
        y: y !== null ? parseFloat(y) : entity.position.y
      }));
    }

    function setVelocity(id, x, y) {
      const entity = entities.find(e => e.id === id);
      if (!entity || !entity.velocity) return;

      ws.send(JSON.stringify({
        type: 'setVelocity',
        entityId: id,
        x: x !== null ? parseFloat(x) : entity.velocity.x,
        y: y !== null ? parseFloat(y) : entity.velocity.y
      }));
    }

    connect();
  </script>
</body>
</html>`
