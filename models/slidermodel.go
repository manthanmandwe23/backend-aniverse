package models

import "time"

type SliderItem struct {
	ID        string    `bson:"_id,omitempty" json:"id,omitempty"`
	Title     string    `bson:"title,omitempty" json:"title,omitempty"`
	Subtitle  string    `bson:"subtitle,omitempty" json:"subtitle,omitempty"`
	Image     string    `bson:"image,omitempty" json:"image,omitempty"` // public URL or path (e.g. /uploads/sliders/xxx.jpg)
	Link      string    `bson:"link,omitempty" json:"link,omitempty"`   // optional watch/link
	Featured  bool      `bson:"featured" json:"featured"`
	CreatedAt time.Time `bson:"created_at,omitempty" json:"created_at,omitempty"`
	UpdatedAt time.Time `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
}


// export async function getHomeSlider() {
//   return api.get("/home/slider");
// }
// 
// upload slider image (admin) - formData
// export async function createSliderItem(formData) {
//   return api.post("/admin/slider", formData);
// }
// 
// export async function toggleSliderFeature(id, featured) {
//   return api.patch(`/admin/slider/${id}/feature`, { featured });
// }
// 
// export async function deleteSliderItem(id) {
//   return api.delete(`/admin/slider/${id}`);
// }
// 