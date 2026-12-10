// TinadecUI — public barrel.
//
// Each module exports its public surface here. Consumers should import from
// `@tinadec/ui` (the package root) rather than deep file paths so the module
// boundary stays clean.
//
// Modules:
//   - engine (TinadecUIE + Spatial Canvas) — the pure-TS layout & spatial
//     canvas engine + persistence (DOM-free).
//   - components — the Vue UI library: reactive `useUie` store, `Ui*`
//     primitives, and conversation primitives. Depends one-way on the engine.

export * from './engine'
export {
  FRACTIONAL_KEY_ALPHABET,
  isValidFractionalKey,
  compareFractionalKeys,
  generateKeyBetween,
  generateNKeysBetween,
} from './engine/spatialFractionalIndex'
export {
  compareLwwTimestamps,
  LocalLoopbackSyncAdapter,
  SpatialMultiplayerDocument,
  importLegacySpatialLayout,
  exportToSpatialLayout,
  type SpatialObjectKind,
  type SpatialLwwTimestamp,
  type SpatialDocObject,
  type SpatialPropertyOp,
  type SpatialRejectedOp,
  type SpatialAckPayload,
  type SpatialRemoteDelta,
  type SpatialViewportState,
  type SpatialCollaboratorPresence,
  type SpatialPresenceUpdate,
  type SpatialSyncFrame,
  type ISpatialSyncAdapter,
  type ExternalCrdtSyncContract,
  type UpsertSpatialObjectInput,
  type SpatialMoveChange,
  type SpatialMultiplayerDocumentOptions,
  type SpatialSnapshotInput,
  type LocalLoopbackSyncOptions,
} from './engine/spatialDocument'
export {
  computeSmartGuides,
  alignRects,
  distributeRects,
  computeBoundingSectionRect,
  type SpatialRect,
  type SmartGuideLine,
  type SmartGuidesResult,
  type SpatialAlignMode,
  type SpatialDistributeAxis,
} from './engine/spatialSmartGuides'
export * from './components'
