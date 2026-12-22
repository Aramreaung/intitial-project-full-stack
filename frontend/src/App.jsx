
import { useEffect, useState } from "react";
import { Plus, Pencil, Trash2 } from "lucide-react";

import Sidebar from "./components/Sidebar";
import Header from "./components/Header";
import ProductForm from "./components/ProductForm";

import {
  getProducts,
  createProduct,
  updateProduct,
  deleteProduct,
} from "./services/productservice";

import "./App.css";

const PAGE_SIZE = 10;

const validateProductPage = (result) => {
  if (
    !result ||
    !Array.isArray(result.data) ||
    !Number.isInteger(result.total) ||
    result.total < 0 ||
    !Number.isInteger(result.total_pages) ||
    result.total_pages < 0
  ) {
    throw new Error("Invalid products pagination response");
  }

  return result;
};

const fetchProductPage = async (requestedPage) => {
  let page = requestedPage;
  let result = validateProductPage(
    await getProducts({ page, limit: PAGE_SIZE }),
  );
  const lastPage = Math.max(result.total_pages, 1);
  if (page > lastPage) {
    page = lastPage;
    result = validateProductPage(await getProducts({ page, limit: PAGE_SIZE }));
  }

  return { ...result, page };
};

function App() {
  const [products, setProducts] = useState([]);
  const [pagination, setPagination] = useState({
    page: 1,
    total: 0,
    totalPages: 0,
  });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const [isOpen, setIsOpen] = useState(false);
  const [editingProduct, setEditingProduct] = useState(null);

  const loadProducts = async (requestedPage = 1) => {
    try {
      setLoading(true);
      setError("");

      const result = await fetchProductPage(requestedPage);

      setProducts(result.data);
      setPagination({
        page: result.page,
        total: result.total,
        totalPages: result.total_pages,
      });
    } catch (err) {
      console.error("Load products error:", err);
      setError("ไม่สามารถโหลดข้อมูลสินค้าได้");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    let active = true;

    fetchProductPage(1)
      .then((result) => {
        if (!active) return;
        setProducts(result.data);
        setPagination({
          page: result.page,
          total: result.total,
          totalPages: result.total_pages,
        });
      })
      .catch((err) => {
        if (!active) return;
        console.error("Load products error:", err);
        setError("ไม่สามารถโหลดข้อมูลสินค้าได้");
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, []);

  // Open Add Form
  const handleAdd = () => {
    setEditingProduct(null);
    setIsOpen(true);
  };

  // Open Edit Form
  const handleEdit = (product) => {
    setEditingProduct(product);
    setIsOpen(true);
  };

  // Save Product
  const handleSubmit = async (formData) => {
    try {
      if (editingProduct) {
        console.log("Editing Product:", editingProduct);
        console.log("Product ID:", editingProduct.id);
        await updateProduct(editingProduct.id, formData);
      } else {
        await createProduct(formData);
      }
      if (!window.confirm("ต้องการแก้ไขสินค้านี้ใช่หรือไม่?")) {
        return;
      }
      setIsOpen(false);
      setEditingProduct(null);
      await loadProducts(pagination.page);
    } catch (err) {
      console.error("Save product error:", err);
      alert("ไม่สามารถบันทึกข้อมูลสินค้าได้");
    }
  };

  // Delete Product
  const handleDelete = async (product) => {
    console.log("Deleting Product:", product);
    console.log("Product ID:", product?.id);

    if (!product?.id) {
      alert("ไม่พบ ID ของสินค้า");
      return;
    }

    if (!window.confirm("ต้องการลบสินค้านี้ใช่หรือไม่?")) {
      return;
    }

    try {
      await deleteProduct(product.id);
      await loadProducts(pagination.page);
      alert("ลบสินค้าสำเร็จ");
    } catch (err) {
      console.error("Delete error:", err);
      console.error("Backend Response:", err.response?.data);
      alert("ไม่สามารถลบสินค้าได้");
    }
  };

  const totalProducts = pagination.total;

  const inStock = products.filter(
    (p) => Number(p.stock) > 0
  ).length;

  const outOfStock = products.filter(
    (p) => Number(p.stock) <= 0
  ).length;

  return (
    <div className="app-layout">
      <Sidebar />

      <main className="main-content">
        <Header />

        <div className="dashboard-content">
          <h2>Dashboard</h2>
          <p>Welcome to your inventory management system.</p>

          <div className="stats-grid">
            <div className="stat-card">
              <span>Total Products</span>
              <h2>{totalProducts}</h2>
              <p>All registered products</p>
            </div>

            <div className="stat-card">
              <span>In Stock (this page)</span>
              <h2>{inStock}</h2>
              <p>Visible products available</p>
            </div>

            <div className="stat-card">
              <span>Out of Stock (this page)</span>
              <h2>{outOfStock}</h2>
              <p>Visible products unavailable</p>
            </div>
          </div>

          <div className="product-section">
            <div className="product-header">
              <h2>Product Management</h2>

              <button className="add-button" onClick={handleAdd}>
                <Plus size={18} />
                Add Product
              </button>
            </div>

            {loading && <p>Loading products...</p>}
            {error && <p className="error-message">{error}</p>}

            {!loading && !error && (
              <div className="table-wrapper">
                <table className="product-table">
                  <thead>
                    <tr>
                      <th>ID</th>
                      <th>Product Name</th>
                      <th>Description</th>
                      <th>Price</th>
                      <th>Stock</th>
                      <th>Actions</th>
                    </tr>
                  </thead>

                  <tbody>
                    {products.length === 0 ? (
                      <tr>
                        <td colSpan="6">No products found</td>
                      </tr>
                    ) : (
                      products.map((product) => (
                        <tr key={product.id}>
                          <td>{product.id}</td>
                          <td>{product.name}</td>
                          <td>{product.description}</td>
                          <td>
                            {Number(product.price).toLocaleString()}
                          </td>
                          <td>{product.stock}</td>
                          <td>
                            <div className="action-buttons">
                              <button
                                className="edit-button"
                                onClick={() => handleEdit(product)}
                                title="Edit"
                              >
                                <Pencil size={16} />
                              </button>

                              <button
                                className="delete-button"
                                onClick={() => handleDelete(product)}
                                title="Delete"
                              >
                                <Trash2 size={16} />
                              </button>
                            </div>
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            )}

            <div className="pagination-controls" aria-label="Product pages">
              <button
                type="button"
                onClick={() => loadProducts(pagination.page - 1)}
                disabled={loading || pagination.page <= 1}
              >
                Previous
              </button>
              <span>
                Page {pagination.page} of {Math.max(pagination.totalPages, 1)} (
                {pagination.total} products)
              </span>
              <button
                type="button"
                onClick={() => loadProducts(pagination.page + 1)}
                disabled={
                  loading ||
                  pagination.page >= pagination.totalPages
                }
              >
                Next
              </button>
            </div>
          </div>
        </div>
      </main>

      <ProductForm
        isOpen={isOpen}
        onClose={() => {
          setIsOpen(false);
          setEditingProduct(null);
        }}
        onSubmit={handleSubmit}
        editingProduct={editingProduct}
      />
    </div>
  );
}

export default App;
