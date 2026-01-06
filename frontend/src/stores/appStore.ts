import { create } from 'zustand';
import type { Connection } from '../types';

interface AppState {
  currentConnection: Connection | null;
  currentDatabase: string | null;
  currentCollection: string | null;
  sidebarOpen: boolean;
  viewMode: 'json' | 'table';
  setCurrentConnection: (conn: Connection | null) => void;
  setCurrentDatabase: (db: string | null) => void;
  setCurrentCollection: (coll: string | null) => void;
  toggleSidebar: () => void;
  setSidebarOpen: (open: boolean) => void;
  setViewMode: (mode: 'json' | 'table') => void;
}

export const useAppStore = create<AppState>((set) => ({
  currentConnection: null,
  currentDatabase: null,
  currentCollection: null,
  sidebarOpen: true,
  viewMode: 'table',
  setCurrentConnection: (conn) =>
    set({
      currentConnection: conn,
      currentDatabase: null,
      currentCollection: null,
    }),
  setCurrentDatabase: (db) =>
    set({
      currentDatabase: db,
      currentCollection: null,
    }),
  setCurrentCollection: (coll) => set({ currentCollection: coll }),
  toggleSidebar: () => set((state) => ({ sidebarOpen: !state.sidebarOpen })),
  setSidebarOpen: (open) => set({ sidebarOpen: open }),
  setViewMode: (mode) => set({ viewMode: mode }),
}));
