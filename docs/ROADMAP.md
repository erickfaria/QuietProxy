# Validation before scheduling

1. With consenting test accounts, record only OS/app versions, network
   type and outcomes. Establish a direct baseline, then configure explicit
   chat and media ports. Confirm actual forwarding with a controlled private
   test network that can separately deny direct connections from the app to its servers.
2. Exchange text and media in both directions. Stop forwarding mid-session,
   send pending messages, wait through reconnect attempts and enable again.
   Verify delivery, duplicates and media recovery. Repeat with direct egress
   allowed to detect fallback. Distinguish push alerts from message delivery.
3. Repeat across Wi-Fi, mobile data, VPN interruption, sleep, host reboot
   and network loss. Test linked devices, voice and video separately. Record
   bypasses and failures. Do not collect payloads, contacts or identifiers.
4. Test on Raspberry Pi ARM64 and evaluate outer TLS only if needed.

After validation, add local atomic schedule storage, weekly multi-interval
days, all-day settings, timezone/DST tests and next transition display.
Proposed precedence: explicit manual hold until released, then temporary
pause (15/30/60/120/240 minutes or next local midnight), then schedule.
Making a manual choice cancels an existing pause. Starting a pause replaces
a hold. Recompute from persisted rules and expiry on restart. Show remaining
time and the active rule. These features are pending.

## Beta 2 field checks

Repeat the local HTTP POST with Firefox on Android after a fresh load.
Verify both login modes, a dashboard shortcut and status polling. Check
LAN and VPN addresses independently, including IPv6 where supported.
The automated origin tests simulate request headers. They do not establish
how a specific phone, browser extension or gateway rewrites them.
