
import { useState } from "react";
import { X } from "lucide-react";

function ProductForm({ isOpen, onClose, onSubmit, editingProduct }) {
  const [form, setForm] = useState({
    name: "",
    description: "",
    price: "",
    stock: "",
  });

  const [previousProduct, setPreviousProduct] = useState(editingProduct);

  // Reset form when selected product changes
  if (previousProduct !== editingProduct) {
    setPreviousProduct(editingProduct);

    setForm({
      name: editingProduct?.name || "",
      description: editingProduct?.description || "",
      price: editingProduct?.price ?? "",
      stock: editingProduct?.stock ?? "",
    });
  }

  if (!isOpen) return null;

  const handleChange = (e) => {
    const { name, value } = e.target;

    setForm((prev) => ({
      ...prev,
      [name]: value,
    }));
  };

  const handleSubmit = (e) => {
    e.preventDefault();

    onSubmit({
      name: form.name.trim(),
      description: form.description.trim(),
      price: Number(form.price),
      stock: Number(form.stock),
    });
  };

  return (
    <div className="modal-overlay">
      <div className="product-modal">
        <div className="modal-header">
          <h2>
            {editingProduct ? "Edit Product" : "Add Product"}
          </h2>

          <button type="button" onClick={onClose}>
            <X size={20} />
          </button>
        </div>

        <form onSubmit={handleSubmit}>
          <label>Product Name</label>
          <input
            name="name"
            value={form.name}
            onChange={handleChange}
            required
          />

          <label>Description</label>
          <textarea
            name="description"
            value={form.description}
            onChange={handleChange}
          />

          <label>Price</label>
          <input
            type="number"
            name="price"
            min="0"
            step="0.01"
            value={form.price}
            onChange={handleChange}
            required
          />

          <label>Stock</label>
          <input
            type="number"
            name="stock"
            min="0"
            step="1"
            value={form.stock}
            onChange={handleChange}
            required
          />

          <div className="modal-actions">
            <button type="button" onClick={onClose}>
              Cancel
            </button>

            <button type="submit" className="save-button">
              Save Product
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

export default ProductForm;
