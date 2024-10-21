//* Loop through all dropdown buttons to toggle between hiding and showing its dropdown content - This allows the user to have multiple dropdowns without any conflict */
var dropdown = document.getElementsByClassName("dropdown-btn");
var i;

for (i = 0; i < dropdown.length; i++) {
  dropdown[i].addEventListener("click", function () {
    this.classList.toggle("active");
    var dropdownContent = this.nextElementSibling;
    if (dropdownContent.style.display === "block") {
      dropdownContent.style.display = "none";
    } else {
      dropdownContent.style.display = "block";
    }
  });
}


// Upload Image in posts
function previewImage(event) {
  const file = event.target.files[0];
  const img = document.getElementById('img');

  const reader = new FileReader();

  reader.onload = function (e) {
    img.src = e.target.result;
    img.style.display = 'block';
  }

  reader.readAsDataURL(file);
}