package main

import "fmt"

type NotificationBuilder struct {
	Title    string
	SubTitle string
	Message  string
	Image    string
	Icon     string
	Priority int
	NotType  string
}

func newNotificationBuilder() *NotificationBuilder {
	return &NotificationBuilder{}
}

func (nb *NotificationBuilder) SetTitle(title string) {
	nb.Title = title
}

func (nb *NotificationBuilder) SetSubTitle(subtitle string) {
	nb.SubTitle = subtitle
}
func (nb *NotificationBuilder) SetMessage(message string) {
	nb.Message = message
}
func (nb *NotificationBuilder) SetImage(image string) {
	nb.Image = image
}
func (nb *NotificationBuilder) SetIcon(icon string) {
	nb.Icon = icon
}
func (nb *NotificationBuilder) SetPriority(priority int) {
	nb.Priority = priority
}
func (nb *NotificationBuilder) SetType(notType string) {
	nb.NotType = notType
}
func (nb *NotificationBuilder) Build() (*Notifaction, error) {
	if nb.Icon != "" && nb.SubTitle == "" {
		return nil, fmt.Errorf("icon kullanırken subtitle vermek zorundasın")
	}
	if nb.Priority >= 5 {
		return nil, fmt.Errorf("öncelik değeri 5 kadar olabilir")
	}
	return &Notifaction{
		title:    nb.Title,
		subTitle: nb.SubTitle,
		message:  nb.Message,
		image:    nb.Image,
		icon:     nb.Icon,
		priority: nb.Priority,
		notType:  nb.NotType,
	}, nil
}
