import { authedRequest, hasUserToken } from "../lib/api";

export type CartItem = {
  productID: string;
  name: string;
  price: number;
  quantity: number;
};

type RawCartItem = {
  productId?: string;
  product_id?: string;
  productName?: string;
  product_name?: string;
  priceCents?: number;
  price_cents?: number;
  quantity?: number;
};

type CartResp = { items?: RawCartItem[] };

function normalizeItem(raw: RawCartItem): CartItem {
  return {
    productID: raw.productId || raw.product_id || "",
    name: raw.productName || raw.product_name || "",
    price: raw.priceCents ?? raw.price_cents ?? 0,
    quantity: raw.quantity ?? 1
  };
}

function normalizeCart(resp: CartResp): CartItem[] {
  return (resp.items || []).map(normalizeItem);
}

export async function fetchCartItems(): Promise<CartItem[]> {
  if (!hasUserToken()) return [];
  const out = await authedRequest<CartResp>("/cart");
  return normalizeCart(out);
}

export async function addToCart(item: Omit<CartItem, "quantity">, quantity: number): Promise<CartItem[]> {
  const out = await authedRequest<CartResp>("/cart/items", {
    method: "POST",
    body: JSON.stringify({
      productID: item.productID,
      productName: item.name,
      priceCents: item.price,
      quantity
    })
  });
  return normalizeCart(out);
}

export async function setCartItems(items: CartItem[]): Promise<CartItem[]> {
  await authedRequest("/cart", { method: "DELETE" });
  let latest: CartItem[] = [];
  for (const item of items) {
    latest = await addToCart(
      { productID: item.productID, name: item.name, price: item.price },
      item.quantity
    );
  }
  return latest;
}

export async function updateCartQty(productID: string, quantity: number): Promise<CartItem[]> {
  const out = await authedRequest<CartResp>(`/cart/items/${productID}`, {
    method: "PUT",
    body: JSON.stringify({ quantity })
  });
  return normalizeCart(out);
}

export async function removeCartItem(productID: string): Promise<CartItem[]> {
  const out = await authedRequest<CartResp>(`/cart/items/${productID}`, { method: "DELETE" });
  return normalizeCart(out);
}

export async function clearCart(): Promise<void> {
  await authedRequest("/cart", { method: "DELETE" });
}
