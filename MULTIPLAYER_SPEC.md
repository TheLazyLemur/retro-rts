# Multiplayer Spec

## Architecture

Server-authoritative model. Server runs simulation at 30 tick/sec, clients render what server sends.

```
┌──────────┐      inputs       ┌──────────┐      inputs       ┌──────────┐
│ Client 1 │ ────────────────► │  Server  │ ◄──────────────── │ Client 2 │
│ (render) │ ◄──────────────── │  (sim)   │ ────────────────► │ (render) │
└──────────┘      state        └──────────┘      state        └──────────┘
```

## Limits

| Resource | Max | Bits |
|----------|-----|------|
| Entities (total) | 256 | 8 |
| Units per team | 100 | - |
| Buildings per team | 28 | - |
| Map size | 512×512 px | 8+8 (2px grid) |
| Health | 127 | 7 |
| Unit types | 4 | 2 |
| Building types | 16 | 4 |
| Teams | 2 | 1 |
| Gold | 32,767 | 15 |
| Damage per hit | 31 | 5 |
| Movement | ±7 px/tick | 4 |

## Protocol

### Transport

Raw TCP with Nagle disabled. No WebSocket overhead.

```go
conn.SetNoDelay(true)
```

### Client → Server (Inputs)

```
MOVE:     0x01 | cursor_x(16) | cursor_y(16)
SELECT:   0x02 | x1(16) | y1(16) | x2(16) | y2(16)
COMMAND:  0x03 | target_x(16) | target_y(16)
BUILD:    0x04 | building_type(8) | x(16) | y(16)
PRODUCE:  0x05 | building_id(8) | unit_type(8)
```

Input packet: 1-9 bytes depending on action.

### Server → Client (State)

Event-based delta compression. 8-bit entity IDs for byte-alignment.

**Header:**
```
tick:         16 bits
event_count:  8 bits
= 3 bytes
```

**Events (byte-aligned for fast parsing):**

| Event | Bytes | Format |
|-------|-------|--------|
| MOVE | 3 | `0x01` + id(8) + dx(4) + dy(4) |
| ATTACK | 4 | `0x02` + attacker(8) + target(8) + dmg(8) |
| DEATH | 2 | `0x03` + id(8) |
| SPAWN | 5 | `0x04` + id(8) + x(8) + y(8) + flags(8) |
| DAMAGE | 3 | `0x05` + id(8) + health(8) |
| BUILD | 5 | `0x06` + id(8) + x(8) + y(8) + type(8) |
| GOLD | 4 | `0x07` + player(8) + amount(16) |

**Flags byte (SPAWN):**
```
bits 0-1: unit_type (0-3)
bit 2:    team (0-1)
bits 3-7: health_percent (0-31 → 0-100%)
```

**Full state sync (on connect or desync):**
```
FULL_SYNC: 0xFF | entity_count(8) | [entities...]

Entity (5 bytes):
  id:       8 bits
  x:        8 bits (2px grid)
  y:        8 bits (2px grid)
  flags:    8 bits (type + team + state)
  health:   8 bits (percentage)
```

## Bandwidth Estimates

| Scenario | Bytes/tick | Bytes/sec (30fps) |
|----------|------------|-------------------|
| Idle | 3 | 90 |
| Light action | 18 | 540 |
| Heavy combat | 50 | 1,500 |
| Full sync (256 ent) | ~1,300 | one-time |

**Target: < 2 KB/sec per client**

## Tick Rate

- Server: 30 ticks/sec (33ms per tick)
- Client render: 60 fps (interpolate between states)
- Input send rate: 30/sec (with every tick)

## Connection Flow

```
1. Client connects via raw TCP
2. Server sends FULL_SYNC
3. Client sends READY
4. Server starts sending deltas
5. Client sends inputs each tick
6. On disconnect: 5 sec timeout before forfeit
```

## Lobby System

```
CREATE_LOBBY  → lobby_code(6 chars)
JOIN_LOBBY    → lobby_code → success/fail
LOBBY_READY   → start countdown
GAME_START    → both clients receive initial state
```

## Latency Handling

- Input buffer: 2-3 ticks (66-100ms)
- Client-side prediction: none (server authoritative)
- Interpolation: lerp positions between received states
- Jitter buffer: 2 ticks

## Desync Recovery

Server is authoritative. If client detects anomaly:
1. Client sends RESYNC request
2. Server sends FULL_SYNC
3. Client rebuilds state

## Security

- Server validates all inputs
- Rate limit: max 30 inputs/sec
- Invalid input = ignored
- Anti-cheat: server runs all simulation

## Implementation Phases

### Phase 1: Local Split-Screen
- Two input handlers
- Shared game state
- Validates architecture

### Phase 2: LAN/Direct Connect
- Raw TCP server
- State serialization
- Basic lobby

### Phase 3: Online
- Relay server (or WebRTC)
- Matchmaking
- Reconnection

## Data Structures

### Serialized Entity (5 bytes)
```go
type NetEntity struct {
    ID     uint8  // entity ID (0-255)
    X      uint8  // 2px grid (0-255 → 0-510px)
    Y      uint8  // 2px grid (0-255 → 0-510px)
    Flags  uint8  // type(2) + team(1) + state(5)
    Health uint8  // percentage (0-100)
}
```

### Event Types
```go
const (
    EventMove   = 0x01  // 3 bytes
    EventAttack = 0x02  // 4 bytes
    EventDeath  = 0x03  // 2 bytes
    EventSpawn  = 0x04  // 5 bytes
    EventDamage = 0x05  // 3 bytes
    EventBuild  = 0x06  // 5 bytes
    EventGold   = 0x07  // 4 bytes
    EventSync   = 0xFF  // variable
)
```

### Input Packet
```go
type InputPacket struct {
    Action uint8
    Data   [8]byte  // fixed size, unused bytes = 0
}
```

### State Packet
```go
type StatePacket struct {
    Tick       uint16
    EventCount uint8
    Events     []byte  // packed events
}
```

## Wire Format

All values little-endian. Events are byte-aligned for simple parsing.

**Example MOVE event (3 bytes):**
```
byte 0: 0x01 (event type)
byte 1: entity_id
byte 2: [dx:4][dy:4] (signed nibbles, -8 to +7)
```

**Example ATTACK event (4 bytes):**
```
byte 0: 0x02 (event type)
byte 1: attacker_id
byte 2: target_id
byte 3: damage
```

No bit-packing across bytes. Fast to parse with simple array indexing.
