FROM golang
WORKDIR /forum
COPY . .
RUN go build -o main .
EXPOSE 8080
CMD [ "./main" ]
# docker build -t your_image_name .
# docker run -p 8080:8080 your_image_name

