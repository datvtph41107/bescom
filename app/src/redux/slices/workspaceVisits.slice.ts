import { createSlice } from '@reduxjs/toolkit';
import type { PayloadAction } from '@reduxjs/toolkit';
import type { RootState } from '../store.ts';
import { selectSession, retryProfile } from './session.slice.ts';

type Visit = { id: string; openedAt: number };
type WorkspaceVisits = { recent: Visit[]; favorites: string[] };
const initial = (): WorkspaceVisits => ({ recent: [], favorites: [] });

// Presentation only, scoped to the current verified browser selection.
// No server snapshots, grants, or authorization decisions are stored here.
const slice = createSlice({
    name: 'workspaceVisits',
    initialState: initial(),
    reducers: {
        recordWorkspaceVisit(state, { payload }: PayloadAction<Visit>) {
            state.recent = [payload, ...state.recent.filter(v => v.id !== payload.id)].slice(0, 30);
        },
        toggleWorkspaceFavorite(state, { payload }: PayloadAction<string>) {
            state.favorites = state.favorites.includes(payload)
                ? state.favorites.filter(id => id !== payload)
                : [...state.favorites, payload].slice(-100);
        },
    },
    extraReducers: builder => builder
        .addCase(selectSession, initial)
        .addCase(retryProfile, initial),
});
export const { recordWorkspaceVisit, toggleWorkspaceFavorite } = slice.actions;
export const selectWorkspaceVisits = (state: RootState) => state.workspaceVisits;
export default slice.reducer;
