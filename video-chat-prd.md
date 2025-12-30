# Video Chat MVP - Product Requirements Document

## Problem
Need a simple way to connect 2+ people on video calls without platform friction.

## Solution
Browser-based video chat using WebRTC. Share a link, join a room, done.

## Core MVP Features (Week 1)

### Must Have
1. **Room Creation** - Generate unique room URLs
2. **Join Room** - Enter room via URL, no login required
3. **Video/Audio** - Real-time video and audio streaming
4. **2-8 Participants** - Support small group calls
5. **Mute Controls** - Toggle audio/video on/off

### Explicitly Out of Scope
- Screen sharing
- Chat messages
- Recording
- User accounts
- Room persistence beyond session
- Mobile apps (browser only)
- Call quality indicators
- Backgrounds/filters

## Technical Architecture

### Frontend
- **SvelteKit** - Single page, minimal state
- **simple-peer** or **peerjs** - WebRTC wrapper library
- **MediaDevices API** - Camera/mic access

### Backend
- **Go** - Lightweight signaling server
- **WebSocket** - Peer connection coordination
- **PostgreSQL** - Room state (optional, can skip for MVP)

### Infrastructure
- TURN server for NAT traversal (can use free Twilio TURN or self-host coturn)
- Single Digital Ocean droplet

## User Flow

1. User lands on homepage
2. Click "Create Room" → generates `/room/[id]`
3. Share URL with others
4. Participants join → auto-connect via WebRTC
5. Room dies when last person leaves

## Data Model (Minimal)

```
rooms (optional, could be in-memory only)
- id (uuid)
- created_at
- expires_at
```

No user data. No permissions. Rooms are ephemeral.

## Success Metrics (Post-Launch)

- Room creation rate
- Average participants per room
- Average session duration
- Connection success rate

## Timeline

- **Day 1-2**: Signaling server (Go + WebSocket)
- **Day 3-4**: Frontend with WebRTC integration
- **Day 5**: TURN setup and NAT traversal
- **Day 6-7**: Bug fixes, connection handling

## Open Questions

1. Room ID format? (8-char random string vs UUID)
2. Max participants? (Start at 4, test to 8)
3. Room expiry? (Die on last leave vs 24hr TTL)
4. Custom TURN or use free tier? (Twilio TURN free tier = 500GB/mo)

## Decision: Pure P2P or SFU?

**MVP = Pure P2P** (mesh network)
- Simpler to build
- No media server costs
- Scales to ~6 people before quality degrades
- Can upgrade to SFU later if needed

## Tech Choices Rationale

- **PeerJS over simple-peer**: Better docs, room abstraction built-in
- **Go signaling**: Fast, handles WebSocket well, you know it
- **No database**: Keep state in memory, rooms are ephemeral
- **No authentication**: Friction killer, privacy by obscurity

## Non-Negotiables

- Works on first try (no refreshRequired)
- < 3 second time to first video frame
- Clean, minimal UI (one screen, no navigation)
- Handles disconnects gracefully (auto-reconnect)

## Launch Strategy

1. Build it
2. Use it yourself for real calls
3. If it works well for you, share with friends
4. Monitor for issues
5. Decide if worth expanding

---

**Estimated Time to Working Prototype**: 5-7 days solo
**Estimated Cost**: $12/mo (DO droplet) + domain
