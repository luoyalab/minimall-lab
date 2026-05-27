export type CartItem = {
  productID: string;
  name: string;
  price: number;
  quantity: number;
};

const CART_KEY = "minimall_cart_items";

export function getCartItems(): CartItem[] {
  return JSON.parse(localStorage.getItem(CART_KEY) || "[]") as CartItem[];
}

export function setCartItems(items: CartItem[]): void {
  localStorage.setItem(CART_KEY, JSON.stringify(items));
}

export function addToCart(item: Omit<CartItem, "quantity">, quantity: number): void {
  const items = getCartItems();
  const idx = items.findIndex((v) => v.productID === item.productID);
  if (idx >= 0) {
    items[idx].quantity += quantity;
  } else {
    items.push({ ...item, quantity });
  }
  setCartItems(items);
}
