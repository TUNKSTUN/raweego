import { create } from "zustand";
import { persist } from "zustand/middleware";

export const useAuthStore = create(
  persist(
    (set, get) => ({
      // Auth state
      user: null,
      token: null,
      isAuthenticated: false,
      role: null,
      permissions: [],

      // Auth actions
      setUser: (user) => set({ user, isAuthenticated: !!user }),
      setToken: (token) => set({ token }),
      setRole: (role) => set({ role }),
      setPermissions: (permissions) => set({ permissions }),

      login: async (email, password) => {
        // AUTH BYPASS - Auto-login for development
        const mockUser = {
          id: "admin-1",
          email: email || "admin@raweego.com",
          name: "Admin User",
          role: "admin",
          permissions: [
            "users:read",
            "users:write",
            "users:delete",
            "analytics:read",
            "billing:read",
            "notifications:send",
            "documents:read",
            "system:admin",
          ],
        };

        set({
          user: mockUser,
          token: "mock-jwt-token-bypass",
          isAuthenticated: true,
          role: mockUser.role,
          permissions: mockUser.permissions,
        });
        return mockUser;

        // Original auth code (commented out for development)
        // try {
        //   const response = await fetch("/api/admin/auth/login", {
        //     method: "POST",
        //     headers: { "Content-Type": "application/json" },
        //     body: JSON.stringify({ email, password }),
        //   });

        //   if (!response.ok) throw new Error("Login failed");

        //   const { user, token } = await response.json();
        //   set({
        //     user,
        //     token,
        //     isAuthenticated: true,
        //     role: user.role,
        //     permissions: user.permissions,
        //   });
        //   return user;
        // } catch (error) {
        //   console.error("Login error:", error);
        //   throw error;
        // }
      },

      logout: () => {
        set({
          user: null,
          token: null,
          isAuthenticated: false,
          role: null,
          permissions: [],
        });
      },

      hasPermission: (permission) => {
        const { permissions } = get();
        return permissions.includes(permission);
      },
    }),
    {
      name: "raweego-control-plane-auth",
      partialize: (state) => ({
        token: state.token,
        user: state.user,
        role: state.role,
        permissions: state.permissions,
      }),
    },
  ),
);
