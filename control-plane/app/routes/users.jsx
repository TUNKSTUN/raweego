/**
 * Users Management Page
 */

import { useEffect, useState } from "react";
import { Outlet } from "react-router-dom";
import { MainLayout } from "../components/Layout.jsx";
import { getAPIClient } from "../api/index.js";
import {
  Search,
  MoreVertical,
  Trash2,
  Shield,
  Mail,
  Calendar,
  AlertCircle,
} from "lucide-react";

export default function UsersPage() {
  const api = getAPIClient();
  const [users, setUsers] = useState([]);
  const [filteredUsers, setFilteredUsers] = useState([]);
  const [isLoading, setIsLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState("");
  const [filterPlan, setFilterPlan] = useState("all");
  const [selectedUser, setSelectedUser] = useState(null);

  useEffect(() => {
    loadUsers();
  }, []);

  useEffect(() => {
    filterUsers();
  }, [users, searchTerm, filterPlan]);

  const loadUsers = async () => {
    try {
      setIsLoading(true);
      // const data = await api.getUsers();
      // setUsers(data.users);

      // Mock data
      setUsers([
        {
          id: "user1",
          email: "john@example.com",
          name: "John Doe",
          plan: "pro",
          status: "active",
          joined: "2024-01-15",
          lastLogin: "2024-06-23",
          listeningHours: 145,
          documents: 23,
        },
        {
          id: "user2",
          email: "jane@example.com",
          name: "Jane Smith",
          plan: "free",
          status: "active",
          joined: "2024-02-20",
          lastLogin: "2024-06-22",
          listeningHours: 32,
          documents: 5,
        },
      ]);
    } catch (error) {
      console.error("Error loading users:", error);
    } finally {
      setIsLoading(false);
    }
  };

  const filterUsers = () => {
    let filtered = users;

    if (searchTerm) {
      filtered = filtered.filter(
        (u) =>
          u.email.toLowerCase().includes(searchTerm.toLowerCase()) ||
          u.name.toLowerCase().includes(searchTerm.toLowerCase()),
      );
    }

    if (filterPlan !== "all") {
      filtered = filtered.filter((u) => u.plan === filterPlan);
    }

    setFilteredUsers(filtered);
  };

  const handleSuspend = async (userId) => {
    if (!window.confirm("Suspend this user?")) return;
    try {
      // await api.suspendUser(userId);
      alert("User suspended (mock)");
      loadUsers();
    } catch (error) {
      console.error("Error suspending user:", error);
    }
  };

  const handleDelete = async (userId) => {
    if (!window.confirm("Delete this user permanently?")) return;
    try {
      // await api.deleteUser(userId);
      alert("User deleted (mock)");
      loadUsers();
    } catch (error) {
      console.error("Error deleting user:", error);
    }
  };

  return (
    <MainLayout>
      <div className="max-w-7xl mx-auto">
        {/* Header */}
        <div className="mb-6">
          <h1 className="text-3xl font-bold text-foreground">Users</h1>
          <p className="text-muted-foreground">Manage and monitor user accounts</p>
        </div>

        {/* Filters */}
        <div className="bg-card border border-border rounded-lg p-4 mb-6">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            {/* Search */}
            <div className="relative">
              <Search
                size={18}
                className="absolute left-3 top-3 text-muted-foreground"
              />
              <input
                type="text"
                placeholder="Search by email or name..."
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
                className="w-full px-3 py-2 bg-background border border-input rounded-md focus:outline-none focus:ring-2 focus:ring-primary pl-10"
              />
            </div>

            {/* Plan Filter */}
            <select
              value={filterPlan}
              onChange={(e) => setFilterPlan(e.target.value)}
              className="w-full px-3 py-2 bg-background border border-input rounded-md focus:outline-none focus:ring-2 focus:ring-primary"
            >
              <option value="all">All Plans</option>
              <option value="free">Free</option>
              <option value="basic">Basic</option>
              <option value="pro">Pro</option>
              <option value="enterprise">Enterprise</option>
            </select>

            {/* Results */}
            <div className="flex items-center justify-between p-2 bg-secondary rounded">
              <span className="text-sm text-muted-foreground">
                {filteredUsers.length} users
              </span>
              <button
                onClick={loadUsers}
                className="text-primary hover:text-primary-hover text-sm font-medium"
              >
                Refresh
              </button>
            </div>
          </div>
        </div>

        {/* Nested route outlet */}
        <Outlet />

        {/* Users Table */}
        <div className="bg-card border border-border rounded-lg overflow-hidden">
          {isLoading ? (
            <div className="p-8 text-center">
              <div className="inline-block h-8 w-8 animate-spin rounded-full border-4 border-secondary border-r-primary"></div>
              <p className="mt-2 text-muted-foreground">Loading users...</p>
            </div>
          ) : filteredUsers.length === 0 ? (
            <div className="p-8 text-center">
              <AlertCircle size={32} className="mx-auto text-muted-foreground mb-2" />
              <p className="text-muted-foreground">No users found</p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full">
                <thead className="bg-secondary border-b border-border">
                  <tr>
                    <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase">
                      User
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase">
                      Plan
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase">
                      Usage
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase">
                      Joined
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase">
                      Actions
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border">
                  {filteredUsers.map((user) => (
                    <tr
                      key={user.id}
                      className="hover:bg-secondary/50 transition-colors"
                    >
                      <td className="px-6 py-4">
                        <div>
                          <p className="font-medium text-foreground">
                            {user.name}
                          </p>
                          <p className="text-sm text-muted-foreground flex items-center gap-1 mt-1">
                            <Mail size={14} />
                            {user.email}
                          </p>
                        </div>
                      </td>
                      <td className="px-6 py-4">
                        <span
                          className={`px-3 py-1 rounded-full text-xs font-semibold ${
                            user.plan === "pro"
                              ? "bg-primary/10 text-primary"
                              : user.plan === "basic"
                                ? "bg-secondary text-secondary-foreground"
                                : "bg-muted text-muted-foreground"
                          }`}
                        >
                          {user.plan.toUpperCase()}
                        </span>
                      </td>
                      <td className="px-6 py-4 text-sm text-muted-foreground">
                        <div>
                          <p>{user.listeningHours}h listening</p>
                          <p>{user.documents} documents</p>
                        </div>
                      </td>
                      <td className="px-6 py-4 text-sm">
                        <p className="text-foreground flex items-center gap-1">
                          <Calendar size={14} />
                          {new Date(user.joined).toLocaleDateString()}
                        </p>
                        <p className="text-muted-foreground text-xs mt-1">
                          Last: {new Date(user.lastLogin).toLocaleDateString()}
                        </p>
                      </td>
                      <td className="px-6 py-4">
                        <div className="flex items-center gap-2">
                          <button
                            onClick={() => handleSuspend(user.id)}
                            className="p-1 text-destructive hover:bg-destructive/10 rounded"
                            title="Suspend user"
                          >
                            <Shield size={18} />
                          </button>
                          <button
                            onClick={() => handleDelete(user.id)}
                            className="p-1 text-destructive hover:bg-destructive/10 rounded"
                            title="Delete user"
                          >
                            <Trash2 size={18} />
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </MainLayout>
  );
}
