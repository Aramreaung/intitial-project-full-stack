
import { Bell, Search, UserCircle } from "lucide-react";

function Header() {
  return (
    <header className="header">
      <div className="header-title">
        <h1>Product Management</h1>
        <p>Manage your products and inventory</p>
      </div>

      <div className="header-actions">
        <button className="icon-button">
          <Search size={20} />
        </button>

        <button className="icon-button">
          <Bell size={20} />
        </button>

        <div className="user-profile">
          <UserCircle size={32} />
          <div>
            <strong>Administrator</strong>
            <small>Admin</small>
          </div>
        </div>
      </div>
    </header>
  );
}

export default Header;
