
import {
  LayoutDashboard,
  Package,
  Settings,
  LogOut
} from "lucide-react";

function Sidebar() {
  return (
    <aside className="sidebar">
      <div className="sidebar-logo">
        <Package size={28} />
        <h2>My Inventory</h2>
      </div>

      <nav>
        <a href="#" className="active">
          <LayoutDashboard size={20} />
          Dashboard
        </a>

        <a href="#">
          <Package size={20} />
          Products
        </a>

        <a href="#">
          <Settings size={20} />
          Settings
        </a>
      </nav>

      <div className="sidebar-bottom">
        <a href="#">
          <LogOut size={20} />
          Logout
        </a>
      </div>
    </aside>
  );
}

export default Sidebar;
